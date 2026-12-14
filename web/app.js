const PIECES = {
  P: "\u2659", N: "\u2658", B: "\u2657", R: "\u2656", Q: "\u2655", K: "\u2654",
  p: "\u265F", n: "\u265E", b: "\u265D", r: "\u265C", q: "\u265B", k: "\u265A",
};

const boardEl = document.getElementById("board");
const statusEl = document.getElementById("status");
const movesEl = document.getElementById("moves");
const evalEl = document.getElementById("evalbar");
const metaEl = document.getElementById("meta");

let api = null;
let fen = "";
let history = [];
let selected = null;
let legal = [];
let thinking = false;

function parseBoard(f) {
  const grid = [];
  const rows = f.split(" ")[0].split("/");
  for (const row of rows) {
    const line = [];
    for (const ch of row) {
      if (/\d/.test(ch)) {
        for (let i = 0; i < Number(ch); i++) line.push("");
      } else {
        line.push(ch);
      }
    }
    grid.push(line);
  }
  return grid;
}

function squareName(file, rank) {
  return String.fromCharCode(97 + file) + (8 - rank);
}

function render() {
  const grid = parseBoard(fen);
  boardEl.innerHTML = "";
  const last = history.length ? history[history.length - 1] : null;
  for (let rank = 0; rank < 8; rank++) {
    for (let file = 0; file < 8; file++) {
      const name = squareName(file, rank);
      const sq = document.createElement("div");
      sq.className = "sq " + ((rank + file) % 2 === 0 ? "light" : "dark");
      sq.dataset.square = name;
      const piece = grid[rank][file];
      if (piece) sq.textContent = PIECES[piece];
      if (selected === name) sq.classList.add("sel");
      if (legal.some((m) => m.slice(0, 2) === name && m.length === 4)) sq.classList.add("target");
      if (last && (last.slice(0, 2) === name || last.slice(2, 4) === name)) sq.classList.add("last");
      sq.addEventListener("click", () => onClick(name));
      boardEl.appendChild(sq);
    }
  }
  updateEval();
}

function updateEval() {
  if (!api) return;
  const score = api.evaluate(fen);
  const clamped = Math.max(-800, Math.min(800, score));
  const pct = 50 + (clamped / 800) * 45;
  evalEl.style.height = pct + "%";
}

function renderMoves() {
  movesEl.innerHTML = "";
  for (let i = 0; i < history.length; i += 2) {
    const li = document.createElement("li");
    const num = document.createElement("span");
    num.className = "num";
    num.textContent = (i / 2 + 1) + ".";
    li.appendChild(num);
    li.appendChild(document.createTextNode(history[i] + (history[i + 1] ? "  " + history[i + 1] : "")));
    movesEl.appendChild(li);
  }
  movesEl.scrollTop = movesEl.scrollHeight;
}

function setStatus(text) {
  statusEl.textContent = text;
}

function gameOver() {
  const moves = api.legalMoves(fen);
  if (moves.length) return false;
  setStatus(api.inCheck(fen) ? "Checkmate." : "Stalemate.");
  return true;
}

function onClick(name) {
  if (thinking || !api) return;
  const from = selected;
  if (from) {
    const move = legal.find((m) => m.slice(0, 2) === from && m.slice(2, 4) === name);
    if (move) {
      playMove(move);
      return;
    }
  }
  const candidates = api.legalMoves(fen).filter((m) => m.slice(0, 2) === name);
  selected = candidates.length ? name : null;
  legal = candidates;
  render();
}

function playMove(move) {
  const next = api.apply(fen, move);
  if (!next) return;
  fen = next;
  history.push(move);
  selected = null;
  legal = [];
  render();
  renderMoves();
  if (gameOver()) return;
  engineTurn();
}

function engineTurn() {
  thinking = true;
  setStatus("Engine thinking");
  setTimeout(() => {
    const started = performance.now();
    const res = api.bestMove(fen, 900);
    const ms = Math.round(performance.now() - started);
    if (!res || !res.move) {
      thinking = false;
      return;
    }
    fen = api.apply(fen, res.move);
    history.push(res.move);
    metaEl.textContent =
      "depth " + res.depth + " · " + res.nodes.toLocaleString() + " nodes · " +
      ms + " ms · score " + res.score;
    thinking = false;
    render();
    renderMoves();
    if (gameOver()) return;
    setStatus("Your move");
  }, 30);
}

function newGame() {
  fen = api.startFen();
  history = [];
  selected = null;
  legal = [];
  thinking = false;
  metaEl.textContent = "";
  render();
  renderMoves();
  setStatus("Your move");
}

document.getElementById("new").addEventListener("click", newGame);
document.getElementById("undo").addEventListener("click", () => {
  if (thinking || history.length < 2) return;
  history.pop();
  history.pop();
  fen = api.startFen();
  for (const m of history) fen = api.apply(fen, m);
  selected = null;
  legal = [];
  render();
  renderMoves();
  setStatus("Your move");
});

async function boot() {
  const go = new Go();
  const result = await WebAssembly.instantiateStreaming(fetch("pawnwise.wasm?v=" + Date.now()), go.importObject);
  go.run(result.instance);
  for (let i = 0; i < 200 && !window.pawnwise; i++) {
    await new Promise((r) => setTimeout(r, 20));
  }
  api = window.pawnwise;
  if (!api) {
    setStatus("Engine failed to load");
    return;
  }
  newGame();
}

boot().catch((err) => {
  setStatus("Engine failed to load");
  console.error(err);
});
