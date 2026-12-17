package service

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"lunar-tear/server/internal/gametime"
	"lunar-tear/server/internal/masterdata"
	"lunar-tear/server/internal/model"
	"lunar-tear/server/internal/panelmission"
	"lunar-tear/server/internal/runtime"
	"lunar-tear/server/internal/store"
)

type PanelMissionWebServer struct {
	users    store.UserRepository
	sessions store.SessionRepository
	holder   *runtime.Holder
}

type panelMissionReceiveRequest struct {
	MissionId int32 `json:"missionId"`
}

type panelMissionCompleteRequest struct {
	PageId int32 `json:"pageId"`
}

type panelMissionReceiveResponse struct {
	Reward     masterdata.WebviewPossession `json:"reward"`
	Cell       panelmission.CellView        `json:"cell"`
	PageReward panelmission.PageRewardView  `json:"pageReward"`
}

type panelMissionCompleteResponse struct {
	Rewards []masterdata.WebviewPossession `json:"rewards"`
	Page    panelmission.PageView          `json:"page"`
}

func NewPanelMissionWebServer(users store.UserRepository, sessions store.SessionRepository, holder *runtime.Holder) *PanelMissionWebServer {
	return &PanelMissionWebServer{users: users, sessions: sessions, holder: holder}
}

func (s *PanelMissionWebServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /web/api/panelmission/{id}", s.handleState)
	mux.HandleFunc("POST /web/api/panelmission/{id}/receive", s.handleReceive)
	mux.HandleFunc("POST /web/api/panelmission/{id}/complete", s.handleComplete)

	return mux
}

func (s *PanelMissionWebServer) handleState(w http.ResponseWriter, r *http.Request) {
	log.Printf("[PanelMissionWeb] state: id=%s", r.PathValue("id"))

	anecdoteId, userId, err := s.resolve(r)
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	user, err := s.users.LoadUser(userId)
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	language := model.LanguageTypeFromName(r.URL.Query().Get("language"))
	view, err := panelmission.BuildAnecdote(s.holder.Get().WebviewPanelMission, &user, anecdoteId, language, gametime.NowMillis())
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	writePanelMissionJSON(w, http.StatusOK, view)
}

func (s *PanelMissionWebServer) handleReceive(w http.ResponseWriter, r *http.Request) {
	log.Printf("[PanelMissionWeb] receive: id=%s", r.PathValue("id"))

	anecdoteId, userId, err := s.resolve(r)
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	var req panelMissionReceiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePanelMissionError(w, model.PanelMissionErrorNotFound)
		return
	}

	catalog := s.holder.Get().WebviewPanelMission
	nowMillis := gametime.NowMillis()

	var received []masterdata.WebviewPossession
	var claimErr error

	after, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		received, claimErr = panelmission.ReceiveCell(catalog, user, anecdoteId, req.MissionId, nowMillis)
		if claimErr != nil {
			return
		}

		for _, reward := range received {
			addGift(user, int32(reward.PossessionType), reward.PossessionId, reward.Count, model.GiftTextIdPanelMission, nowMillis)
		}
	})
	if claimErr != nil {
		writePanelMissionError(w, claimErr)
		return
	}
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	cell, err := panelmission.BuildCell(catalog, &after, req.MissionId)
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	page, err := panelmission.BuildPage(catalog, &after, anecdoteId, catalog.PageByMission[req.MissionId].PageId, model.LanguageTypeFromName(r.URL.Query().Get("language")))
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	writePanelMissionJSON(w, http.StatusOK, panelMissionReceiveResponse{Reward: received[0], Cell: cell, PageReward: page.PageReward})
}

func (s *PanelMissionWebServer) handleComplete(w http.ResponseWriter, r *http.Request) {
	log.Printf("[PanelMissionWeb] complete: id=%s", r.PathValue("id"))

	anecdoteId, userId, err := s.resolve(r)
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	var req panelMissionCompleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePanelMissionError(w, model.PanelMissionErrorNotFound)
		return
	}

	catalog := s.holder.Get().WebviewPanelMission
	nowMillis := gametime.NowMillis()

	var rewards []masterdata.WebviewPossession
	var claimErr error

	after, err := s.users.UpdateUser(userId, func(user *store.UserState) {
		rewards, claimErr = panelmission.CompletePage(catalog, user, anecdoteId, req.PageId, nowMillis)
		if claimErr != nil {
			return
		}

		for _, reward := range rewards {
			addGift(user, int32(reward.PossessionType), reward.PossessionId, reward.Count, model.GiftTextIdPanelMission, nowMillis)
		}
	})
	if claimErr != nil {
		writePanelMissionError(w, claimErr)
		return
	}
	if err != nil {
		writePanelMissionError(w, err)
		return
	}

	page, err := panelmission.BuildPage(catalog, &after, anecdoteId, req.PageId, model.LanguageTypeFromName(r.URL.Query().Get("language")))
	if err != nil {
		writePanelMissionError(w, err)
		return
	}
	if rewards == nil {
		rewards = []masterdata.WebviewPossession{}
	}

	writePanelMissionJSON(w, http.StatusOK, panelMissionCompleteResponse{Rewards: rewards, Page: page})
}

func (s *PanelMissionWebServer) resolve(r *http.Request) (anecdoteId int32, userId int64, err error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		return 0, 0, model.PanelMissionErrorNotFound
	}

	userId, err = s.sessions.ResolveUserId(r.URL.Query().Get("sessionKey"))
	if err != nil {
		return 0, 0, model.PanelMissionErrorSession
	}

	return int32(id), userId, nil
}

func writePanelMissionError(w http.ResponseWriter, err error) {
	code := model.PanelMissionErrorInternal
	status := http.StatusInternalServerError

	var known model.PanelMissionError
	if errors.As(err, &known) {
		code = known
		switch known {
		case model.PanelMissionErrorSession:
			status = http.StatusUnauthorized
		case model.PanelMissionErrorNotFound:
			status = http.StatusNotFound
		case model.PanelMissionErrorNotClaimable:
			status = http.StatusConflict
		case model.PanelMissionErrorClosed:
			status = http.StatusForbidden
		}
	} else {
		log.Printf("[PanelMissionWeb] %v", err)
	}

	writePanelMissionJSON(w, status, map[string]string{"error": string(code)})
}

func writePanelMissionJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("[PanelMissionWeb] write response: %v", err)
	}
}
