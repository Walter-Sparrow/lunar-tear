(function () {
  'use strict';

  const NS = window.PanelMission = window.PanelMission || {};
  const ASSETS = '/web/panelmission-assets';
  const SVG = 'http://www.w3.org/2000/svg';

  // ja and ko are not translated yet: override entries of their copy of the English table.
  const EN = {
    duration: 'Duration',
    progress: 'Progress',
    receive: 'Receive',
    details: 'Details',
    next: 'Next',
    close: 'Close',
    receiveReward: 'Receive Reward',
    missionComplete: 'Mission Complete',
    received: '{name} × {count} received.',
    obtainedAll: 'Obtained the above items.',
    giftBox: 'Rewards were sent to your gift box.',
    missionDetails: 'Mission Details',
    rewards: 'Rewards',
    clearConditions: 'Clear Conditions',
    allCostumes: '{name} (all costumes)',
    try: 'Try',
    questWithCharacters: 'Clear Quest {number} of Main Quest ({difficulty}), Chapter {chapter}: {chapterName} with all the below characters in your loadout',
    mainHardTimes: 'Clear a main quest (Hard) {count} times',
    dailyTimes: 'Clear a daily quest {count} times',
    error: 'Error',
    errors: {
      session: 'Your session has expired.',
      closed: 'This event is not available now.',
      not_found: 'The page could not be found.',
      not_claimable: 'This reward cannot be received now.',
      network: 'Could not connect to the server.',
      generic: 'An error occurred.'
    }
  };
  const UI = { en: EN, ja: Object.assign({}, EN), ko: Object.assign({}, EN) };

  const BOARD = { cols: 9, rows: 5, aspect: 1632.5 / 904 };
  const DESIGN = {
    3: { w: 583, h: 282, bottom: 186, gx: 0.009, gy: 0.0225, btn: [130, 29], button: 137 },
    4: { w: 437.5, h: 205.5, bottom: 156, gx: 0.0056, gy: 0.0237, btn: [107, 27], button: 110.5 }
  };
  const PAGE_FADE_MS = 1500;
  const ARROW_FADE_MS = 250;

  const params = new URLSearchParams(location.search);
  const pathParts = location.pathname.split('/');
  const lang = ['en', 'ja', 'ko'].indexOf(pathParts[2]) >= 0 ? pathParts[2] : 'en';
  const missionId = pathParts[pathParts.length - 1];
  const ui = UI[lang];

  const S = {
    api: null,
    texts: { mission: {}, possession: {}, quest: {}, character: {} },
    pages: [],
    idx: 0,
    busy: false,
    gen: 0,
    tiles: [],
    cellEls: {},
    L: null
  };

  const $ = (id) => document.getElementById(id);
  const stage = $('stage');
  const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
  const anim = (el, keyframes, options) =>
    el.animate(keyframes, Object.assign({ fill: 'both' }, options)).finished;

  function el(tag, cls, parent, text) {
    const node = document.createElement(tag);
    if (cls) node.className = cls;
    if (text !== undefined) node.textContent = text;
    if (parent) parent.appendChild(node);
    return node;
  }

  function svg(width, height, inner, cls) {
    const node = document.createElementNS(SVG, 'svg');
    node.setAttribute('viewBox', '0 0 ' + width + ' ' + height);
    node.setAttribute('preserveAspectRatio', 'none');
    if (cls) node.setAttribute('class', cls);
    node.innerHTML = inner;
    return node;
  }

  // No sound assets exist; the calls mark where each effect belongs.
  function playSe(name) { void name; }

  function closeWebview() {
    location.href = 'uniwebview://close?close=1';
  }

  function openInformation() {
    location.href = 'uniwebview://information?goto=information';
  }

  async function request(method, path, body) {
    const query = new URLSearchParams({ sessionKey: params.get('sessionKey') || '' });
    if (method === 'GET') query.set('language', params.get('language') || '');
    let res;
    try {
      res = await fetch('/web/api/panelmission/' + missionId + path + '?' + query, {
        method: method,
        headers: body ? { 'Content-Type': 'application/json' } : {},
        body: body ? JSON.stringify(body) : undefined
      });
    } catch (e) {
      throw new Error('network');
    }
    let data = null;
    try {
      data = await res.json();
    } catch (e) {
      data = null;
    }
    if (!res.ok || !data || data.error) throw new Error((data && data.error) || 'generic');
    return data;
  }

  async function loadTexts() {
    try {
      const res = await fetch(ASSETS + '/texts/' + lang + '.json');
      const data = await res.json();
      S.texts = { mission: data.mission || {}, possession: data.possession || {}, quest: data.quest || {}, character: data.character || {} };
    } catch (e) {
      // Names fall back to ids; the page stays usable.
    }
  }

  const pad = (n) => String(n).padStart(2, '0');

  function formatDate(ms) {
    const d = new Date(ms);
    return pad(d.getMonth() + 1) + '/' + pad(d.getDate()) + '/' + d.getFullYear() + ' ' +
      pad(d.getHours()) + ':' + pad(d.getMinutes());
  }

  const rewardName = (r) => S.texts.possession[r.possessionType + '_' + r.possessionId] || r.possessionType + '_' + r.possessionId;
  const rewardLine = (r) => rewardName(r) + ' × ' + r.count;
  const missionName = (cell) => S.texts.mission[cell.missionId] || '';
  const artUrl = (page) => ASSETS + '/art/' + lang + '/' + page.artId + '.png';

  function hexButton(label, w, h, cls) {
    const btn = el('button', 'hexbtn ' + (cls || ''));
    if (w) {
      btn.style.width = w + 'px';
      btn.style.height = h + 'px';
    }
    btn.type = 'button';
    el('span', '', btn, label);
    return btn;
  }

  function dialogOrnament(parent) {
    el('div', 'orn l', parent);
    el('div', 'orn r', parent);
  }

  function knotBig() {
    const diamond = (cx, cy, r) => 'M' + cx + ' ' + (cy - r) + ' L' + (cx + r) + ' ' + cy + ' L' + cx + ' ' + (cy + r) + ' L' + (cx - r) + ' ' + cy + ' Z';
    const petal = [[-17, -24], [-27, -36], [0, -63], [27, -36], [9, -17]];
    let hooks = '';
    for (let i = 0; i < 4; i++) {
      hooks += '<path d="M' + petal.map((p) => {
        const x = [p[0], -p[1], -p[0], p[1]][i];
        const y = [p[1], p[0], -p[1], -p[0]][i];
        return (100 + x) + ' ' + (100 + y);
      }).join(' L') + '"/>';
    }
    return svg(200, 200,
      // the sprite is meant to be added to the picture: its brightness becomes the glow's opacity
      '<filter id="kglow"><feColorMatrix type="matrix" values="0 0 0 0 1  0 0 0 0 .96  0 0 0 0 .85  .6 .6 .6 0 0"/></filter>' +
      '<image filter="url(#kglow)" href="' + ASSETS + '/ui/effect_panel_unlocked_light_add.png" x="-1.4" y="-1.4" width="203" height="203" preserveAspectRatio="none"/>' +
      '<g fill="none" stroke="#ead9c9" stroke-opacity=".85" stroke-width="1">' +
      '<path d="' + diamond(100, 100, 98) + '"/><path d="' + diamond(100, 100, 92) + '"/>' +
      '<path stroke-width=".9" d="' + diamond(15, 100, 5) + diamond(185, 100, 5) + diamond(100, 15, 5) + diamond(100, 185, 5) + '"/></g>' +
      '<g fill="none" stroke="#f6f1ea" stroke-width="3.3">' + hooks +
      '<path stroke-width="2.9" d="' + diamond(100, 85, 21) + diamond(115, 100, 21) + diamond(100, 115, 21) + diamond(85, 100, 21) + '"/></g>', 'knot');
  }

  const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));

  // A control drawn at `unit` CSS px per design px is at least a finger (44 CSS px) tall to the touch: the missing
  // height, per side in design px, is added to its hit area (at most `limit`, so neighbours stay out of reach).
  const FINGER = 44;
  const reach = (unit, height, limit) => clamp((FINGER / unit - height) / 2, 0, limit || 12);

  function layout() {
    const W = document.documentElement.clientWidth || window.innerWidth;
    const H = document.documentElement.clientHeight || window.innerHeight;
    const asp = W / H;
    const s = Math.min(W / 1920, H / 1080);
    const ox = (W - 1920 * s) / 2;
    const ws = W / 1920;
    const up = clamp(1 + 0.35 * (asp - 16 / 9), 1, 1.14);
    const below = Math.max(0, 16 / 9 - asp);
    const hw = ws * (asp >= 16 / 9 ? up : 1 - 0.112 * below);
    const ramp = clamp((asp - 16 / 9) / (2.155 - 16 / 9), 0, 1);
    const dw = ws * (asp >= 16 / 9 ? up * (1 + 0.017 * ramp) : 1 - 0.187 * below);
    const closeW = asp >= 16 / 9 ? 1 - 0.036 * ramp : 1 - 0.494 * below;
    const tw = ws * (asp >= 16 / 9 ? up : Math.max(0.7, 1 - 0.674 * below));

    const by = 148 * s;
    const bw = Math.min(0.97 * W, BOARD.aspect * (H - 176 * s));
    const bh = bw / BOARD.aspect;
    const bx = (W - bw) / 2;
    const sb = bh / 904;

    const rw = clamp(0.9905 + 0.2247 * (asp - 4 / 3), 0.97, 1.12);
    const rh = clamp(0.946 + 0.0742 * (asp - 4 / 3), 0.93, 1.01);
    const gw = Math.min(rw * bw, 0.985 * W);
    const gh = rh * bh;
    const gx = (W - gw) / 2 - 8 * sb * clamp((2 - asp) / 0.22, 0, 1);
    const gy = by + Math.max(0, ((bh - gh) / 2 - 9.5 * sb) * 1.25);
    const wide = clamp((1.09 - rw) / 0.1, 0, 1);

    const grid = {};
    [3, 4].forEach((n) => {
      const d = DESIGN[n];
      const gapX = d.gx * gw;
      const gapY = d.gy * gh;
      const pw = (gw - (n - 1) * gapX) / n;
      const ph = (gh - (n - 1) * gapY) / n;
      const u = Math.min(hw, ph / d.bottom, pw / (d.w * 0.65));
      const top = 0.3 * Math.max(0, ph - d.h * u) / u;
      const tf = clamp(tw / u, 0.5, 1.25);
      // the hit area of the panel's button stays inside the panel (the button's sprite hangs 5 px below its box)
      const btnTop = d.button + 1.5 * top;
      const room = Math.min(btnTop, ph / u - btnTop - d.btn[1] - 5) - 2;
      grid[n] = { n: n, pw: pw, ph: ph, dx: pw + gapX, dy: ph + gapY, u: u, tf: tf, top: top, hx: reach(u, d.btn[1], Math.max(0, Math.min(60, room))) };
    });

    const cs = 0.5331;
    const cardW = cs * bh;
    const cardLeft = Math.max(bx - 0.0573 * bw, 0.017 * W);
    const uc = Math.max(hw * (1 + 0.035 * ramp), Math.min(H / 1080, 1.34 * ws));
    const right = ox + 1920 * s;
    const fx = cardLeft + cardW * (1.1176 - 0.0356 * wide);
    const cardBottom = by + bh / 2 + cs * bw / 2;

    const L = {
      W: W, H: H, s: s, hw: hw, board: { x: bx, y: by, w: bw, h: bh, tw: bw / BOARD.cols, th: bh / BOARD.rows },
      g: { x: gx, y: gy, w: gw, h: gh }, grid: grid, sb: sb,
      word: { cx: gx + gw / 2, cy: gy + gh / 2, ax: 0.882 + 0.118 * wide, ay: 0.911 + 0.089 * wide,
        ox: (8.9 * clamp((2 - asp) / 0.22, 0, 1) + 4.5 * wide) * sb, oy: (-0.3 + 16.1 * wide) * sb },
      card: { cs: cs, tx: cardLeft + cardW / 2 - (bx + bw / 2) }, uc: uc
    };
    S.L = L;

    const set = (k, v) => stage.style.setProperty(k, v);
    set('--s', s);
    set('--ox', ox + 'px');
    set('--hw', hw);
    set('--hl', ox + 'px');
    set('--hwd', 1920 * s / hw + 'px');
    set('--hf', tw / hw);
    set('--hxh', reach(hw, 45, 36) + 'px');
    set('--hxt', Math.min(reach(hw, 45, 36), 20) + 'px');
    set('--hxd', reach(Math.min(dw, 0.92 * H / 567), 44, 32));   // dialog buttons grow upwards twice this much (nothing sits below them)
    set('--hxc', Math.max(0, Math.min(reach(uc, 44, 40), (H - cardBottom) / uc - 1)));
    set('--hxdd', reach(Math.min(ws * up, 0.92 * H / 567), 40, 24));
    set('--du', Math.min(dw, 0.92 * H / 567));
    set('--cb', closeW * ws / Math.min(dw, 0.92 * H / 567));
    set('--dd', Math.min(ws * up, 0.92 * H / 567));
    set('--dtf', tw / dw);
    set('--bx', bx + 'px');
    set('--by', by + 'px');
    set('--bw', bw + 'px');
    set('--bh', bh + 'px');
    set('--cs', cs);
    set('--ctx', L.card.tx + 'px');
    set('--uc', uc);
    set('--tc', tw);
    set('--btf', tw / uc);
    set('--fx', fx + 'px');
    set('--fy', gy - 2 * uc + 'px');
    set('--fw', Math.max(0.2 * W, right - 31 * s - fx) + 'px');
    set('--cbr', W - (right - 32 * s) + 'px');
    set('--cbb', H - cardBottom + 'px');
    return L;
  }

  function fitText(node, tooBig) {
    node.style.removeProperty('--nk');
    for (let k = 0.94; tooBig(node) && k > 0.69; k -= 0.06) node.style.setProperty('--nk', k);
  }
  // (a centred flex row reports no scroll overflow upwards, so the text's own box is measured)
  const overHeight = (n) => {
    const r = document.createRange();
    r.selectNodeContents(n);
    return r.getBoundingClientRect().height > n.getBoundingClientRect().height * 1.02;
  };
  const overWidth = (n) => n.scrollWidth > n.clientWidth + 1;   // layout px of the panel's design box

  function placeGrid() {
    const page = S.pages[S.idx];
    if (!page || !S.L) return;
    const L = S.L;
    const g = L.grid[page.cols];
    $('grid').style.setProperty('--u', g.u);
    $('grid').style.setProperty('--tf', g.tf);
    $('grid').style.setProperty('--pt', g.top + 'px');
    $('grid').style.setProperty('--hx', g.hx);
    page.cells.forEach((cell) => {
      const e = S.cellEls[cell.missionId];
      if (!e) return;
      const r = Math.floor((cell.index - 1) / page.cols);
      const c = (cell.index - 1) % page.cols;
      const x = L.g.x + c * g.dx;
      const y = L.g.y + r * g.dy;
      if (e.panel) {
        const st = e.panel.style;
        st.left = x + 'px';
        st.top = y + 'px';
        st.width = g.pw / g.u + 'px';
        st.height = g.ph / g.u + 'px';
        st.transform = 'scale(' + g.u + ')';
      }
      if (e.word) {
        const w = L.word;
        e.word.style.left = w.cx + w.ax * (x + g.pw / 2 - w.cx) + w.ox + 'px';
        e.word.style.top = w.cy + w.ay * (y + g.ph / 2 - w.cy) + w.oy + 'px';
      }
      if (e.panel) {
        fitText(e.panel.querySelector('.name'), overHeight);
        fitText(e.panel.querySelector('.strip'), overWidth);
      }
      if (e.knot) {
        e.knot.style.left = x + g.pw / 2 + 'px';
        e.knot.style.top = y + g.ph / 2 + 'px';
      }
    });
  }

  function iconFrame(parent, reward) {
    const frame = el('div', 'frame', parent);
    const img = el('img', '', frame);
    img.alt = '';
    img.onerror = () => { img.style.display = 'none'; };
    img.src = ASSETS + '/icons/' + reward.possessionType + '_' + reward.possessionId + '.png';
  }

  function openModal(dlg) {
    stage.classList.add('dialog-open');
    stage.classList.toggle('details-open', dlg.classList.contains('details'));
    anim(dlg, [{ opacity: 0 }, { opacity: 1 }], { duration: 120 });
    return async () => {
      stage.classList.remove('dialog-open', 'details-open');
      await anim(dlg, [{ opacity: 1 }, { opacity: 0 }], { duration: 150 });
      dlg.remove();
    };
  }

  function showDialog(spec) {
    const dlg = el('div', 'dlg' + (spec.small ? ' small' : ''), $('dialog'));
    dialogOrnament(dlg);
    el('div', 'ttl' + (spec.wide ? ' wide' : ''), dlg, spec.title);
    if (spec.rewards) {
      const items = el('div', 'items', dlg);
      spec.rewards.forEach((r) => iconFrame(items, r));
      el('div', 'line', dlg, spec.rewards.length === 1
        ? ui.received.replace('{name}', rewardName(spec.rewards[0])).replace('{count}', spec.rewards[0].count)
        : ui.obtainedAll);
      el('div', 'note', dlg, ui.giftBox);
    } else {
      el('div', 'line', dlg, spec.message);
    }
    const close = hexButton(spec.closeLabel || ui.close, 0, 0, 'grey big');
    dlg.appendChild(close);

    const closeModal = openModal(dlg);
    return new Promise((resolve) => {
      close.addEventListener('click', async () => {
        close.disabled = true;
        await closeModal();
        resolve();
      });
    });
  }

  function describe(cell) {
    const cond = cell.condition;
    if (cond && cond.kind === 'questWithCharacters') {
      const q = S.texts.quest[cond.questId];
      if (q) {
        return ui.questWithCharacters.replace('{number}', q.number).replace('{difficulty}', q.difficulty)
          .replace('{chapter}', q.chapter).replace('{chapterName}', q.chapterName);
      }
    }
    if (cond && cond.kind === 'questFamily') {
      return (cond.family === 'daily' ? ui.dailyTimes : ui.mainHardTimes).replace('{count}', cell.required);
    }
    return missionName(cell);
  }

  function showDetails(cell) {
    const characters = cell.condition && cell.condition.kind === 'questWithCharacters' ? cell.condition.characterIds : null;
    const dlg = el('div', 'dlg details' + (characters ? ' cond' : ''), $('dialog'));
    dialogOrnament(dlg);
    el('div', 'ttl wide', dlg, ui.missionDetails);
    el('div', 'desc', dlg, describe(cell));
    const strip = el('div', 'rstrip', dlg);
    el('span', '', strip, ui.rewards);
    el('span', 'amount', strip, rewardLine(cell.reward));
    el('i', '', el('div', 'pbar', dlg)).style.width = Math.min(100, cell.progress / cell.required * 100) + '%';
    el('div', 'plbl', dlg, ui.progress);
    el('div', 'pcnt', dlg, Math.min(cell.progress, cell.required) + '/' + cell.required);
    if (characters) {
      el('div', 'cc', dlg, ui.clearConditions);
      const list = el('div', 'clist', dlg);
      characters.forEach((id) => {
        el('div', 'crow', list, ui.allCostumes.replace('{name}', S.texts.character[id] || id));
      });
      const thumb = el('i', '', el('div', 'sbar', dlg));
      const syncThumb = () => {
        const fit = list.scrollHeight <= list.clientHeight;
        thumb.style.height = (fit ? 92 : Math.max(8, 100 * list.clientHeight / list.scrollHeight)) + '%';
        thumb.style.top = (fit ? 0 : 100 * list.scrollTop / list.scrollHeight) + '%';
      };
      list.addEventListener('scroll', syncThumb);
      syncThumb();
      el('div', 'sep', dlg);
    }
    const close = hexButton(ui.close, 232, 40, 'grey big');
    close.classList.add('b-close');
    dlg.appendChild(close);
    const closeModal = openModal(dlg);
    close.addEventListener('click', closeModal);
    if (cell.link) {
      const go = hexButton(ui.try, 236, 40, 'big');
      go.classList.add('b-try');
      go.addEventListener('click', () => {
        location.href = 'uniwebview://jump?domainType=' + cell.link.domainType + '&domainId=' + cell.link.domainId;
      });
      dlg.appendChild(go);
    } else {
      close.classList.add('alone');
    }
  }

  async function showError(err) {
    const code = err && err.message;
    await showDialog({
      title: ui.error,
      message: ui.errors[code] || ui.errors.generic,
      small: true
    });
    closeWebview();
  }

  const tilePct = (r, c) => ({ x: c * 100 / BOARD.cols, y: r * 100 / BOARD.rows });

  function buildTiles(page) {
    const tiles = $('tiles');
    tiles.innerHTML = '';
    S.tiles = [];
    const url = 'url("' + artUrl(page) + '")';
    $('card').style.backgroundImage = url;
    const turnedW = 100 * (BOARD.cols / BOARD.rows / BOARD.aspect);
    const turnedH = 10000 / turnedW;
    for (let r = 0; r < BOARD.rows; r++) {
      for (let c = 0; c < BOARD.cols; c++) {
        const src = NS.SCRAMBLE[r][c];
        const o = tilePct(r, c);
        const tile = el('div', 'tile', tiles);
        tile.style.cssText = 'left:' + o.x + '%;top:' + o.y + '%;width:' + 100 / BOARD.cols + '%;height:' + 100 / BOARD.rows + '%';
        const turned = src[2] % 180 !== 0;
        const iw = turned ? turnedW : 100;
        const ih = turned ? turnedH : 100;
        const inner = el('i', '', tile);
        inner.style.cssText = 'width:' + iw + '%;height:' + ih + '%;left:' + (100 - iw) / 2 + '%;top:' + (100 - ih) / 2 + '%;' +
          'background-image:' + url + ';background-position:' + (src[1] / 8 * 100) + '% ' + (src[0] / 4 * 100) + '%;' +
          'transform:rotate(' + src[2] + 'deg)';
        S.tiles.push({ el: tile, row: r, col: c, srcRow: src[0], srcCol: src[1], rot: src[2] });
      }
    }
  }

  function addWord(page, cell, visible) {
    const word = el('div', 'word', $('grid'), cell.word || '');
    if (!visible) word.style.opacity = 0;
    S.cellEls[cell.missionId].word = word;
    placeGrid();
    return word;
  }

  function buildPanel(page, cell) {
    const g = DESIGN[page.cols];
    const panel = el('div', 'panel g' + page.cols + (cell.state === 'locked' ? ' locked' : ''), $('grid'));
    el('div', 'name', panel, missionName(cell));
    el('div', 'strip', panel, rewardLine(cell.reward));
    const bar = el('div', 'bar', panel);
    el('i', '', bar).style.width = Math.min(100, cell.progress / cell.required * 100) + '%';
    el('div', 'lbl', panel, ui.progress);
    el('div', 'cnt', panel, Math.min(cell.progress, cell.required) + '/' + cell.required);

    let btn;
    if (cell.state === 'clear') {
      btn = hexButton(ui.receive, g.btn[0], g.btn[1]);
      btn.addEventListener('click', () => receive(page, cell));
    } else if (cell.state === 'progress') {
      btn = hexButton(ui.details, g.btn[0], g.btn[1], 'details');
      btn.addEventListener('click', () => showDetails(cell));
    } else {
      btn = hexButton(ui.receive, g.btn[0], g.btn[1], 'off');
    }
    panel.appendChild(btn);
    S.cellEls[cell.missionId].panel = panel;
    placeGrid();
  }

  function buildGrid(page) {
    $('grid').innerHTML = '';
    S.cellEls = {};
    page.cells.forEach((cell) => {
      S.cellEls[cell.missionId] = {};
      if (cell.state === 'received') addWord(page, cell, true);
      else buildPanel(page, cell);
    });
  }

  // One sequence (page change, claim, page completion) runs at a time and owns S.gen. Whatever it
  // has scheduled re-checks the generation after every wait: once a newer sequence or a forced page
  // reset has happened, it stops (STALE) instead of touching the page.
  const STALE = new Error('stale');
  function begin() {
    if (S.busy) return 0;
    S.busy = true;
    $('grid').classList.add('busy');
    return ++S.gen;
  }
  function end(gen) {
    if (gen !== S.gen) return;
    S.busy = false;
    $('grid').classList.remove('busy');
  }
  const alive = (gen) => { if (gen !== S.gen) throw STALE; };
  async function wait(gen, ms) {
    await sleep(ms);
    alive(gen);
  }
  // Opacity ramp of a persistent overlay as a CSS transition + inline style. (A finished fill:forwards
  // animation on such an element can outlive cancel() and keep it at its end value: seen in Chrome 124
  // on Android, where it left #grid at opacity 0.)
  async function ramp(gen, node, to, ms, easing) {
    node.style.transition = 'opacity ' + ms + 'ms ' + (easing || 'linear');
    void node.offsetWidth;
    node.style.opacity = to;
    await wait(gen, ms);
  }
  async function play(gen, node, keyframes, options) {
    try {
      await anim(node, keyframes, options);
    } catch (e) {
      alive(gen); // a cancelled animation rejects: that is the reset, not an error
      throw e;
    }
    alive(gen);
  }
  async function sequence(gen, body) {
    try {
      await body();
    } catch (e) {
      if (e !== STALE) throw e;
    } finally {
      end(gen);
    }
  }
  async function timeline(gen, steps) {
    const started = [];
    let elapsed = 0;
    for (const [at, step] of steps) {
      await wait(gen, at - elapsed);
      elapsed = at;
      started.push(Promise.resolve().then(step).then(() => null, (e) => e));
    }

    const failed = (await Promise.all(started)).find(Boolean);
    if (failed) throw failed;
    alive(gen);
  }
  const idle = () => {};

  function drawPageHeader() {
    $('title').textContent = S.api.title;
    $('duration-label').textContent = ui.duration;
    $('duration').textContent = formatDate(S.api.startDatetime) + ' - ' + formatDate(S.api.endDatetime);
    $('indicator').textContent = (S.idx + 1) + '/' + S.pages.length;
    $('prev').classList.toggle('on', canGo(S.idx - 1));
    $('next').classList.toggle('on', canGo(S.idx + 1));
  }

  const canGo = (i) => i >= 0 && i < S.pages.length && !S.pages[i].locked;

  const isFinished = (page) => page.pageReward.state === 'received';
  const allReceived = (page) => page.cells.every((c) => c.state === 'received');

  function setPictureClass(cls, instant) {
    const picture = $('picture');
    const targets = [picture, $('lift')];
    if (instant) targets.forEach((t) => { t.style.transition = 'none'; });
    picture.className = cls;
    if (instant) {
      void picture.offsetWidth;
      targets.forEach((t) => { t.style.transition = ''; });
    }
  }

  function resetStage() {
    const fade = $('fade');
    document.getAnimations().forEach((a) => { if (!a.effect || a.effect.target !== fade) a.cancel(); });
    ['grid', 'tiles', 'card', 'flash', 'picture', 'lift', 'flavor', 'cardbtn-slot'].forEach((id) => {
      const node = $(id);
      node.removeAttribute('style');
      node.className = '';
    });
    $('grid').innerHTML = '';
    $('flavor').innerHTML = '';
    $('cardbtn-slot').innerHTML = '';
    $('dialog').innerHTML = '';
    stage.className = '';
  }

  async function showPage(i) {
    S.idx = i;
    const page = S.pages[i];
    resetStage();
    drawPageHeader();
    buildTiles(page);
    if (isFinished(page)) {
      setPictureClass('colour', true);
      stage.classList.add('mode-card');
      $('card').classList.add('portrait');
      buildFlavor(page, false);
      showCardButton(false);
      return;
    }
    stage.classList.add('mode-board');
    setPictureClass('dim', true);
    buildGrid(page);
  }

  // A page whose cells are all received but whose reward was never taken (e.g. the dialog
  // was closed early) claims it on opening.
  function autoComplete() {
    const page = S.pages[S.idx];
    if (!allReceived(page) || page.pageReward.state !== 'claimable') return;
    setTimeout(() => {
      const gen = S.pages[S.idx] === page ? begin() : 0;
      if (gen) sequence(gen, () => complete(gen, page));
    }, 800);
  }

  // Every page is rendered from state fetched after the last state-changing request: the
  // server creates the next page's missions when a page is completed.
  async function refresh() {
    S.api = await request('GET', '');
    S.pages = S.api.pages;
  }

  async function changePage(i, ms) {
    const gen = begin();
    if (!gen) return;
    const fade = $('fade');
    fade.classList.add('on');
    await sequence(gen, async () => {
      await ramp(gen, fade, 1, ms);
      try {
        await refresh();
      } catch (e) {
        return showError(e);
      }
      alive(gen);
      await showPage(S.pages[i].locked ? S.idx : i);
      await ramp(gen, fade, 0, ms);
    });
    fade.classList.remove('on');
    autoComplete();
  }

  async function receive(page, cell) {
    const gen = begin();
    if (!gen) return;
    await sequence(gen, async () => {
      playSe('receive');
      let res;
      try {
        res = (await Promise.all([request('POST', '/receive', { missionId: cell.missionId }), sleep(235)]))[0];
      } catch (e) {
        return showError(e);
      }
      alive(gen);
      Object.assign(cell, res.cell);
      page.pageReward = res.pageReward;
      await showDialog({ title: ui.receiveReward, wide: true, rewards: [res.reward] });
      alive(gen);
      await reveal(gen, page, cell);
      if (allReceived(page) && page.pageReward.state === 'claimable') {
        await wait(gen, 400);
        await complete(gen, page);
      }
    });
  }

  // Offsets from the Close press of the Receive Reward dialog.
  async function reveal(gen, page, cell) {
    const entry = S.cellEls[cell.missionId];
    const panel = entry.panel;
    let knot;
    let word;

    await timeline(gen, [
      [300, () => {
        knot = entry.knot = knotBig();
        $('grid').appendChild(knot);
        placeGrid();
        anim(knot, [{ transform: 'scale(.9025)' }, { transform: 'scale(1)' }], { duration: 800, easing: 'ease-out' }).catch(() => {});
        playSe('reveal');
      }],
      [400, () => play(gen, panel, [{ opacity: 1 }, { opacity: 0 }], { duration: 400, easing: 'linear' }).then(() => {
        panel.remove();
        word = addWord(page, cell, false);
      })],
      [1200, () => {
        anim(knot, [{ opacity: 1, transform: 'scale(1)' }, { opacity: 0, transform: 'scale(.85)' }], { duration: 500 }).catch(() => {});
      }],
      [2100, () => play(gen, word, [{ opacity: 0 }, { opacity: 1 }], { duration: 800, easing: 'ease-in-out' }).then(() => knot.remove())],
      [3200, idle]
    ]);
  }

  async function complete(gen, page) {
    let res;
    try {
      res = await request('POST', '/complete', { pageId: page.pageId });
      alive(gen);
      await refresh();
    } catch (e) {
      if (e === STALE) throw e;
      return showError(e);
    }
    alive(gen);
    playSe('complete');
    await showDialog({ title: ui.missionComplete, rewards: res.rewards });
    alive(gen);
    await solve(gen, S.pages[S.idx]);
  }

  const rand = (min, max) => min + Math.random() * (max - min);

  // Offsets from the Close press of the Mission Complete dialog.
  async function solve(gen, page) {
    const picture = $('picture');
    const card = $('card');
    const flash = $('flash');
    const order = S.tiles.slice().sort(() => Math.random() - 0.5);

    const jitter = (wave) => () => {
      order.slice(wave * 7, wave * 7 + 7).forEach((t) => {
        t.el.style.zIndex = 1;
        anim(t.el, [
          { transform: 'none' },
          { transform: 'translate(' + rand(-30, 30) * S.L.sb + 'px,' + rand(-30, 30) * S.L.sb + 'px) rotate(' + rand(-30, 30) + 'deg) scale(1.08)', offset: 0.4 },
          { transform: 'none' }
        ], { duration: 280, easing: 'ease-out' }).catch(() => {});
      });
    };
    const flyHome = () => {
      S.tiles.forEach((t) => {
        const dx = (t.srcCol - t.col) * S.L.board.tw;
        const dy = (t.srcRow - t.row) * S.L.board.th;
        anim(t.el, [
          { transform: 'none' },
          { transform: 'translate(' + dx + 'px,' + dy + 'px) rotate(' + -t.rot + 'deg)' }
        ], { duration: 280, delay: rand(0, 150), easing: 'cubic-bezier(.25,.6,.4,1)' }).catch(() => {});
      });
    };

    stage.classList.add('solving');
    S.cellEls = {};

    await timeline(gen, [
      [500, () => {
        $('grid').style.transition = 'opacity .1s linear'; // a style, not an animation: the page reset removes it
        $('grid').style.opacity = 0;
        picture.className = 'lit';
      }],
      [800, jitter(0)],
      [900, jitter(1)],
      [1000, jitter(2)],
      [1280, flyHome],
      [1730, () => {
        $('tiles').style.display = 'none';
        card.style.display = 'block';
      }],
      [2130, () => ramp(gen, flash, 0.72, 330, 'ease-out').then(() => {
        picture.className = 'colour';

        return ramp(gen, flash, 0, 1900, 'cubic-bezier(.2,.5,.3,1)');
      })],
      [4460, () => rotateCard(gen).then(() => {
        $('tiles').style.display = '';
        card.style.display = '';
        stage.classList.remove('solving');
        stage.classList.add('mode-card');
      })],
      [6430, () => revealText(gen, page)]
    ]);
  }

  function rotateCard(gen) {
    const card = $('card');
    playSe('card');
    const cs = S.L.card.cs;
    const frame = (f) => 'translate(' + S.L.card.tx * f + 'px,0) rotate(' + 90 * f + 'deg) scale(' + (1 + (cs - 1) * f) + ')';
    const keyframes = [[0, 0], [0.1, -0.02], [0.86, 1.03], [0.94, 0.99], [1, 1]]
      .map((k) => ({ offset: k[0], transform: frame(k[1]), easing: 'cubic-bezier(.3,0,.55,1)' }));
    card.classList.add('portrait');
    return play(gen, card, keyframes, { duration: 800, fill: 'none' });
  }

  function buildFlavor(page, hidden) {
    const flavor = $('flavor');
    flavor.innerHTML = '';
    // The story text has a line break after every sentence; it is shown as one paragraph.
    const flat = (s) => s.replace(/\s*\n\s*/g, ' ');
    const text = flat(page.flavorText || '');
    const lower = text.toLowerCase();
    const ranges = [];
    (page.highlights || []).forEach((h) => {
      const needle = flat(h.text).toLowerCase();
      let from = -1;
      for (let n = 0; n < h.occurrence; n++) {
        from = lower.indexOf(needle, from + 1);
        if (from < 0) return;
      }
      ranges.push([from, from + needle.length]);
    });
    ranges.sort((a, b) => a[0] - b[0]);
    const out = { hl: [], rest: [] };
    let pos = 0;
    const plain = (end) => {
      if (end > pos) out.rest.push(el('span', '', flavor, text.slice(pos, end)));
      pos = Math.max(pos, end);
    };
    ranges.forEach((r) => {
      if (r[0] < pos) return;
      plain(r[0]);
      out.hl.push(el('span', 'hl', flavor, text.slice(r[0], r[1])));
      pos = r[1];
    });
    plain(text.length);
    if (hidden) out.hl.concat(out.rest).forEach((s) => { s.style.opacity = 0; });
    return out;
  }

  function showCardButton(hidden) {
    const slot = $('cardbtn-slot');
    slot.innerHTML = '';
    const last = !canGo(S.idx + 1);
    const btn = hexButton(last ? ui.close : ui.next, 260, 44, last ? 'grey big' : 'big');
    btn.addEventListener('click', () => {
      if (S.busy) return;
      if (last) closeWebview();
      else changePage(S.idx + 1, PAGE_FADE_MS);
    });
    slot.appendChild(btn);
    if (hidden) {
      btn.style.opacity = 0;
      btn.style.pointerEvents = 'none';
    }
    return btn;
  }

  async function revealText(gen, page) {
    const text = buildFlavor(page, true);
    const btn = showCardButton(true);

    await timeline(gen, [
      [0, () => Promise.all(text.hl.map((s) =>
        play(gen, s, [{ opacity: 0, filter: 'blur(' + 8 * S.L.uc + 'px)' }, { opacity: 1, filter: 'blur(0)' }], { duration: 2000, easing: 'ease-in-out' })))],
      [2000, () => Promise.all(text.rest.map((s) => play(gen, s, [{ opacity: 0 }, { opacity: 1 }], { duration: 3000, easing: 'ease-out' })))],
      [4630, () => play(gen, btn, [{ opacity: 0 }, { opacity: 1 }], { duration: 3100, easing: 'linear' })]
    ]);

    btn.style.pointerEvents = '';
  }

  function firstPage() {
    for (let i = 0; i < S.pages.length; i++) {
      if (!S.pages[i].locked && !isFinished(S.pages[i])) return i;
    }
    return 0;
  }

  function bindHeader() {
    $('back').addEventListener('click', closeWebview);
    $('info').addEventListener('click', openInformation);
    [['prev', -1], ['next', 1]].forEach((a) => {
      $(a[0]).addEventListener('click', () => {
        const to = S.idx + a[1];
        if (canGo(to)) changePage(to, ARROW_FADE_MS);
      });
    });
  }

  async function start() {
    layout();
    window.addEventListener('resize', () => {
      layout();
      placeGrid();
    });
    bindHeader();
    try {
      const results = await Promise.all([request('GET', ''), loadTexts()]);
      S.api = results[0];
      S.pages = S.api.pages;
    } catch (e) {
      return showError(e);
    }
    await showPage(firstPage());
    autoComplete();
  }

  // Dev hook: a forced reset that ends any running sequence.
  NS.showPage = (i) => {
    S.gen++;
    S.busy = false;
    $('fade').style.transition = '';
    $('fade').style.opacity = '';
    $('fade').classList.remove('on');
    return showPage(i);
  };
  NS.ready = start();
})();
