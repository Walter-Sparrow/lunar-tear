package sqlite

import (
	"database/sql"
	"fmt"

	"lunar-tear/server/internal/friend"
	"lunar-tear/server/internal/store"
)

func (s *SQLiteStore) FriendList(userId int64, dayVersion int64) (store.FriendList, error) {
	list := store.FriendList{Friends: []store.FriendEntry{}}

	rows, err := s.db.Query(`SELECT f.friend_user_id,
			received.sent_at IS NOT NULL, COALESCE(received.received_at, 0) != 0, sent.sent_at IS NOT NULL
		FROM friendships f
		LEFT JOIN friend_cheers received ON received.from_user_id = f.friend_user_id AND received.to_user_id = f.user_id AND received.day_version = ?1
		LEFT JOIN friend_cheers sent ON sent.from_user_id = f.user_id AND sent.to_user_id = f.friend_user_id AND sent.day_version = ?1
		WHERE f.user_id = ?2
		ORDER BY f.created_at DESC, f.friend_user_id`, dayVersion, userId)
	if err != nil {
		return list, fmt.Errorf("query friends: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var entry store.FriendEntry
		if err := rows.Scan(&entry.UserId, &entry.CheerReceived, &entry.StaminaReceived, &entry.CheerSent); err != nil {
			return list, fmt.Errorf("scan friend: %w", err)
		}
		list.Friends = append(list.Friends, entry)
	}
	if err := rows.Err(); err != nil {
		return list, err
	}

	err = s.db.QueryRow(`SELECT
			(SELECT COUNT(*) FROM friend_cheers WHERE from_user_id = ?1 AND day_version = ?2),
			(SELECT COUNT(*) FROM friend_cheers WHERE to_user_id = ?1 AND day_version = ?2 AND received_at != 0)`,
		userId, dayVersion).Scan(&list.SentCheerCount, &list.ReceivedCheerCount)
	if err != nil {
		return list, fmt.Errorf("count cheers: %w", err)
	}

	return list, nil
}

func (s *SQLiteStore) IncomingRequestUserIds(userId int64, nowMillis int64) ([]int64, error) {
	rows, err := s.db.Query(`SELECT from_user_id FROM friend_requests
		WHERE to_user_id = ? AND created_at > ? ORDER BY created_at DESC, from_user_id`,
		userId, friend.ExpiryCutoffMillis(nowMillis))
	if err != nil {
		return nil, fmt.Errorf("query incoming requests: %w", err)
	}
	defer rows.Close()

	return scanUserIds(rows)
}

func (s *SQLiteStore) PendingRequestCount(userId int64, nowMillis int64) (int, error) {
	return count(s.db, `SELECT COUNT(*) FROM friend_requests WHERE to_user_id = ? AND created_at > ?`,
		userId, friend.ExpiryCutoffMillis(nowMillis))
}

func (s *SQLiteStore) RecommendedUserIds(userId int64, nowMillis int64, limit int) ([]int64, error) {
	rows, err := s.db.Query(`SELECT u.user_id FROM users u
		JOIN user_login l ON l.user_id = u.user_id
		WHERE u.user_id != ?1
			AND EXISTS (SELECT 1 FROM user_costumes c WHERE c.user_id = u.user_id)
			AND NOT EXISTS (SELECT 1 FROM friendships f WHERE f.user_id = ?1 AND f.friend_user_id = u.user_id)
			AND NOT EXISTS (SELECT 1 FROM friend_requests r WHERE r.created_at > ?2
				AND ((r.from_user_id = ?1 AND r.to_user_id = u.user_id) OR (r.from_user_id = u.user_id AND r.to_user_id = ?1)))
		ORDER BY l.last_login_datetime DESC, u.user_id
		LIMIT ?3`, userId, friend.ExpiryCutoffMillis(nowMillis), limit)
	if err != nil {
		return nil, fmt.Errorf("query recommended users: %w", err)
	}
	defer rows.Close()

	return scanUserIds(rows)
}

func (s *SQLiteStore) AreFriends(userId, otherUserId int64) (bool, error) {
	return exists(s.db, `SELECT 1 FROM friendships WHERE user_id = ? AND friend_user_id = ?`, userId, otherUserId)
}

func (s *SQLiteStore) SendRequest(fromUserId, toUserId int64, nowMillis int64, limits friend.Limits) (friend.Reason, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (friend.Reason, error) {
		if err := deleteExpiredRequests(tx, nowMillis); err != nil {
			return friend.Allowed, err
		}

		facts := friend.SendRequestFacts{IsSelf: fromUserId == toUserId}
		var err error
		if facts.TargetExists, err = exists(tx, `SELECT 1 FROM users WHERE user_id = ?`, toUserId); err != nil {
			return friend.Allowed, err
		}
		if facts.AlreadyFriends, err = exists(tx, `SELECT 1 FROM friendships WHERE user_id = ? AND friend_user_id = ?`, fromUserId, toUserId); err != nil {
			return friend.Allowed, err
		}
		if facts.AlreadyRequested, err = exists(tx, `SELECT 1 FROM friend_requests WHERE from_user_id = ? AND to_user_id = ?`, fromUserId, toUserId); err != nil {
			return friend.Allowed, err
		}
		if facts.SenderFriendCount, err = count(tx, `SELECT COUNT(*) FROM friendships WHERE user_id = ?`, fromUserId); err != nil {
			return friend.Allowed, err
		}
		if facts.TargetFriendCount, err = count(tx, `SELECT COUNT(*) FROM friendships WHERE user_id = ?`, toUserId); err != nil {
			return friend.Allowed, err
		}
		if facts.TargetPendingRequests, err = count(tx, `SELECT COUNT(*) FROM friend_requests WHERE to_user_id = ?`, toUserId); err != nil {
			return friend.Allowed, err
		}

		if reason := friend.CheckSendRequest(facts, limits); reason != friend.Allowed {
			return reason, nil
		}

		if _, err := tx.Exec(`INSERT INTO friend_requests (from_user_id, to_user_id, created_at) VALUES (?, ?, ?)`,
			fromUserId, toUserId, nowMillis); err != nil {
			return friend.Allowed, fmt.Errorf("insert friend request: %w", err)
		}

		return friend.Allowed, nil
	})
}

func (s *SQLiteStore) AcceptRequest(userId, requesterUserId int64, nowMillis int64, limits friend.Limits) (friend.Reason, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (friend.Reason, error) {
		if err := deleteExpiredRequests(tx, nowMillis); err != nil {
			return friend.Allowed, err
		}

		requestPending, err := exists(tx, `SELECT 1 FROM friend_requests WHERE from_user_id = ? AND to_user_id = ?`, requesterUserId, userId)
		if err != nil {
			return friend.Allowed, err
		}
		acceptorFriendCount, err := count(tx, `SELECT COUNT(*) FROM friendships WHERE user_id = ?`, userId)
		if err != nil {
			return friend.Allowed, err
		}
		requesterFriendCount, err := count(tx, `SELECT COUNT(*) FROM friendships WHERE user_id = ?`, requesterUserId)
		if err != nil {
			return friend.Allowed, err
		}

		if reason := friend.CheckAcceptRequest(requestPending, acceptorFriendCount, requesterFriendCount, limits); reason != friend.Allowed {
			return reason, nil
		}

		if _, err := tx.Exec(`DELETE FROM friend_requests
			WHERE (from_user_id = ?1 AND to_user_id = ?2) OR (from_user_id = ?2 AND to_user_id = ?1)`,
			requesterUserId, userId); err != nil {
			return friend.Allowed, fmt.Errorf("delete friend requests: %w", err)
		}
		if _, err := tx.Exec(`INSERT INTO friendships (user_id, friend_user_id, created_at) VALUES (?1, ?2, ?3), (?2, ?1, ?3)`,
			userId, requesterUserId, nowMillis); err != nil {
			return friend.Allowed, fmt.Errorf("insert friendship: %w", err)
		}

		return friend.Allowed, nil
	})
}

func (s *SQLiteStore) DeclineRequests(userId int64, requesterUserIds []int64) error {
	if len(requesterUserIds) == 0 {
		return nil
	}

	in, args := inClause(requesterUserIds)
	if _, err := s.db.Exec(`DELETE FROM friend_requests WHERE to_user_id = ? AND from_user_id IN (`+in+`)`,
		append([]any{userId}, args...)...); err != nil {
		return fmt.Errorf("delete friend requests: %w", err)
	}

	return nil
}

func (s *SQLiteStore) DeleteFriend(userId, friendUserId int64) error {
	return inTx(s.db, func(tx *sql.Tx) error {
		if _, err := tx.Exec(`DELETE FROM friendships
			WHERE (user_id = ?1 AND friend_user_id = ?2) OR (user_id = ?2 AND friend_user_id = ?1)`,
			userId, friendUserId); err != nil {
			return fmt.Errorf("delete friendship: %w", err)
		}
		if _, err := tx.Exec(`DELETE FROM friend_cheers
			WHERE (from_user_id = ?1 AND to_user_id = ?2) OR (from_user_id = ?2 AND to_user_id = ?1)`,
			userId, friendUserId); err != nil {
			return fmt.Errorf("delete cheers: %w", err)
		}

		return nil
	})
}

func (s *SQLiteStore) SendCheer(userId, friendUserId int64, dayVersion, nowMillis int64, limits friend.Limits) (friend.Reason, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (friend.Reason, error) {
		if err := deleteStaleCheers(tx, dayVersion); err != nil {
			return friend.Allowed, err
		}

		isFriend, err := exists(tx, `SELECT 1 FROM friendships WHERE user_id = ? AND friend_user_id = ?`, userId, friendUserId)
		if err != nil {
			return friend.Allowed, err
		}
		alreadyCheered, err := exists(tx, `SELECT 1 FROM friend_cheers WHERE from_user_id = ? AND to_user_id = ? AND day_version = ?`,
			userId, friendUserId, dayVersion)
		if err != nil {
			return friend.Allowed, err
		}
		sentToday, err := count(tx, `SELECT COUNT(*) FROM friend_cheers WHERE from_user_id = ? AND day_version = ?`, userId, dayVersion)
		if err != nil {
			return friend.Allowed, err
		}

		if reason := friend.CheckSendCheer(isFriend, alreadyCheered, sentToday, limits); reason != friend.Allowed {
			return reason, nil
		}

		if err := insertCheer(tx, userId, friendUserId, dayVersion, nowMillis); err != nil {
			return friend.Allowed, err
		}

		return friend.Allowed, nil
	})
}

func (s *SQLiteStore) SendCheers(userId int64, dayVersion, nowMillis int64, limits friend.Limits) ([]int64, error) {
	return inTxResult(s.db, func(tx *sql.Tx) ([]int64, error) {
		if err := deleteStaleCheers(tx, dayVersion); err != nil {
			return nil, err
		}

		sentToday, err := count(tx, `SELECT COUNT(*) FROM friend_cheers WHERE from_user_id = ? AND day_version = ?`, userId, dayVersion)
		if err != nil {
			return nil, err
		}
		rows, err := tx.Query(`SELECT f.friend_user_id FROM friendships f
			WHERE f.user_id = ?1
				AND NOT EXISTS (SELECT 1 FROM friend_cheers c WHERE c.from_user_id = f.user_id AND c.to_user_id = f.friend_user_id AND c.day_version = ?2)
			ORDER BY f.created_at DESC, f.friend_user_id
			LIMIT ?3`, userId, dayVersion, friend.RemainingQuota(limits.MaxSendCheers, sentToday))
		if err != nil {
			return nil, fmt.Errorf("query uncheered friends: %w", err)
		}
		friendUserIds, err := scanUserIds(rows)
		rows.Close()
		if err != nil {
			return nil, err
		}

		for _, friendUserId := range friendUserIds {
			if err := insertCheer(tx, userId, friendUserId, dayVersion, nowMillis); err != nil {
				return nil, err
			}
		}

		return friendUserIds, nil
	})
}

func (s *SQLiteStore) CollectCheer(userId, friendUserId int64, dayVersion, nowMillis int64, limits friend.Limits) (friend.Reason, error) {
	return inTxResult(s.db, func(tx *sql.Tx) (friend.Reason, error) {
		if err := deleteStaleCheers(tx, dayVersion); err != nil {
			return friend.Allowed, err
		}

		cheerAvailable, err := exists(tx, `SELECT 1 FROM friend_cheers
			WHERE from_user_id = ? AND to_user_id = ? AND day_version = ? AND received_at = 0`, friendUserId, userId, dayVersion)
		if err != nil {
			return friend.Allowed, err
		}
		collectedToday, err := count(tx, `SELECT COUNT(*) FROM friend_cheers WHERE to_user_id = ? AND day_version = ? AND received_at != 0`,
			userId, dayVersion)
		if err != nil {
			return friend.Allowed, err
		}

		if reason := friend.CheckCollectCheer(cheerAvailable, collectedToday, limits); reason != friend.Allowed {
			return reason, nil
		}

		if err := markCheerReceived(tx, friendUserId, userId, dayVersion, nowMillis); err != nil {
			return friend.Allowed, err
		}

		return friend.Allowed, nil
	})
}

func (s *SQLiteStore) CollectCheers(userId int64, dayVersion, nowMillis int64, limits friend.Limits) ([]int64, error) {
	return inTxResult(s.db, func(tx *sql.Tx) ([]int64, error) {
		if err := deleteStaleCheers(tx, dayVersion); err != nil {
			return nil, err
		}

		collectedToday, err := count(tx, `SELECT COUNT(*) FROM friend_cheers WHERE to_user_id = ? AND day_version = ? AND received_at != 0`,
			userId, dayVersion)
		if err != nil {
			return nil, err
		}
		rows, err := tx.Query(`SELECT from_user_id FROM friend_cheers
			WHERE to_user_id = ? AND day_version = ? AND received_at = 0
			ORDER BY sent_at, from_user_id
			LIMIT ?`, userId, dayVersion, friend.RemainingQuota(limits.MaxReceiveCheers, collectedToday))
		if err != nil {
			return nil, fmt.Errorf("query uncollected cheers: %w", err)
		}
		friendUserIds, err := scanUserIds(rows)
		rows.Close()
		if err != nil {
			return nil, err
		}

		for _, friendUserId := range friendUserIds {
			if err := markCheerReceived(tx, friendUserId, userId, dayVersion, nowMillis); err != nil {
				return nil, err
			}
		}

		return friendUserIds, nil
	})
}

func deleteExpiredRequests(tx *sql.Tx, nowMillis int64) error {
	if _, err := tx.Exec(`DELETE FROM friend_requests WHERE created_at <= ?`, friend.ExpiryCutoffMillis(nowMillis)); err != nil {
		return fmt.Errorf("delete expired friend requests: %w", err)
	}
	return nil
}

func deleteStaleCheers(tx *sql.Tx, dayVersion int64) error {
	if _, err := tx.Exec(`DELETE FROM friend_cheers WHERE day_version < ?`, dayVersion); err != nil {
		return fmt.Errorf("delete stale cheers: %w", err)
	}
	return nil
}

func insertCheer(tx *sql.Tx, fromUserId, toUserId int64, dayVersion, nowMillis int64) error {
	if _, err := tx.Exec(`INSERT INTO friend_cheers (from_user_id, to_user_id, day_version, sent_at) VALUES (?, ?, ?, ?)`,
		fromUserId, toUserId, dayVersion, nowMillis); err != nil {
		return fmt.Errorf("insert cheer: %w", err)
	}
	return nil
}

func markCheerReceived(tx *sql.Tx, fromUserId, toUserId int64, dayVersion, nowMillis int64) error {
	if _, err := tx.Exec(`UPDATE friend_cheers SET received_at = ? WHERE from_user_id = ? AND to_user_id = ? AND day_version = ?`,
		nowMillis, fromUserId, toUserId, dayVersion); err != nil {
		return fmt.Errorf("mark cheer received: %w", err)
	}
	return nil
}
