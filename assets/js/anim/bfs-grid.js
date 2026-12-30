/* Topic 54: BFS expands in rings (queue) and finds the shortest path; DFS dives deep (stack/recursion) and finds a path, not necessarily the shortest. Both computed here from the same grid. */
GuideAnim.register("bfs-grid", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "Breadth-first search explores a grid in rings of increasing distance using a queue and finds the shortest path; depth-first search follows one branch as deep as possible and finds a longer path");

  const G = ["..#...", ".##.#.", "....#.", "#.#...", "...#.."];
  const R = G.length, C = G[0].length, CELL = 40, X0 = 30, Y0 = 30;
  const dirs = [[-1, 0], [1, 0], [0, -1], [0, 1]]; // same order as the Go code
  const ok = (r, c) => r >= 0 && r < R && c >= 0 && c < C && G[r][c] !== "#";

  // BFS distances and parents
  const dist = {}, par = {};
  const key = (r, c) => r + "," + c;
  dist[key(0, 0)] = 0;
  const q = [[0, 0]];
  while (q.length) {
    const [r, c] = q.shift();
    for (const [dr, dc] of dirs) {
      const nr = r + dr, nc = c + dc;
      if (ok(nr, nc) && dist[key(nr, nc)] === undefined) { dist[key(nr, nc)] = dist[key(r, c)] + 1; par[key(nr, nc)] = key(r, c); q.push([nr, nc]); }
    }
  }
  const goal = key(R - 1, C - 1);
  const bfsPath = new Set();
  for (let k = goal; k; k = par[k]) bfsPath.add(k);
  // DFS (recursive, same neighbor order) until goal; record visit order and path
  const order = {}, dpar = {};
  let n = 0, found = false;
  (function dfs(r, c) {
    if (found) return;
    order[key(r, c)] = n++;
    if (key(r, c) === goal) { found = true; return; }
    for (const [dr, dc] of dirs) {
      const nr = r + dr, nc = c + dc;
      if (ok(nr, nc) && order[key(nr, nc)] === undefined && !found) { dpar[key(nr, nc)] = key(r, c); dfs(nr, nc); }
    }
  })(0, 0);
  const dfsPath = new Set();
  for (let k = goal; k; k = dpar[k]) dfsPath.add(k);
  const maxD = dist[goal];

  const cells = {};
  for (let r = 0; r < R; r++) for (let c = 0; c < C; c++) {
    const rect = S.rect(svg, X0 + c * CELL, Y0 + r * CELL, CELL - 4, CELL - 4, G[r][c] === "#" ? "box-red" : "box-soft");
    const t = S.text(svg, X0 + c * CELL + (CELL - 4) / 2, Y0 + r * CELL + 23, "", "t-small");
    cells[key(r, c)] = { rect, t, wall: G[r][c] === "#" };
  }
  S.text(svg, X0 + 18, Y0 - 8, "start", "t-small");
  S.text(svg, X0 + (C - 1) * CELL + 18, Y0 + R * CELL + 14, "goal", "t-small");

  const side = [0, 1, 2, 3, 4].map((k) => S.text(svg, 300, 60 + k * 26, "", k === 0 ? "t-head" : "t-small", "start"));
  const note = S.text(svg, 20, 284, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 304, "", "t-small", "start");

  const ring = (d) => ({ mode: "bfs", upto: d });
  const st = [
    { ...ring(0), side: ["BFS: queue = [start]", "pop the front, push unseen neighbors", "each cell is labeled with its distance", "", ""], n: ["breadth-first: a FIFO queue (a slice: q[0], q = q[1:])", "start at distance 0"] },
    { ...ring(2), side: ["BFS: rings 1 and 2", "all cells 1 step away come first,", "then all cells 2 steps away", "", ""], n: ["the frontier grows like a ripple", "every cell is reached by a shortest route first"] },
    { ...ring(5), side: ["BFS: rings up to 5", "walls are skipped;", "seen cells are never re-queued", "", ""], n: ["a visited set (map or [][]bool) prevents loops", "O(rows × cols) time and space"] },
    { ...ring(maxD), path: "bfs", side: ["BFS reached the goal", "shortest path: " + maxD + " moves", "(follow parents back from the goal)", "", ""], n: ["first arrival = shortest path in an unweighted grid", "that's why BFS is the answer for \"minimum steps\""] },
    { mode: "dfs", path: "dfs", side: ["DFS: recursion (a stack)", "numbers = visit order", "dives as deep as possible, backtracks", "its path: " + (dfsPath.size - 1) + " moves", "BFS path: " + maxD + " moves"], n: ["depth-first finds A path, not the shortest", "use DFS for reachability, components, backtracking, topo order"] },
  ];
  const steps = [
    { caption: "<b>BFS</b> starts from one cell with a <b>queue</b>. Each step pops the front cell and pushes its unvisited, non-wall neighbors." },
    { caption: "Cells come off the queue in order of distance: all of ring 1, then all of ring 2. The frontier spreads like a ripple." },
    { caption: "Walls are skipped, and a <b>visited</b> set stops cells from being queued twice. Every cell is processed once: <code>O(rows×cols)</code>." },
    { caption: "The first time BFS reaches the goal, it's via a <b>shortest path</b>. Store each cell's parent to rebuild the route. That's <code>ShortestPathGrid</code> in the code below." },
    { caption: "<b>DFS</b> (recursion, or an explicit stack) follows one direction as far as it can and then backtracks. It found a path too, but a longer one. Choose BFS for \"fewest steps\", DFS for \"is it reachable / explore everything\"." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      for (const k in cells) {
        const cl = cells[k];
        if (cl.wall) continue;
        let txt = "", cls = "box-soft";
        if (s.mode === "bfs" && dist[k] !== undefined && dist[k] <= s.upto) {
          txt = String(dist[k]);
          cls = dist[k] === s.upto ? "box-warn" : "box-accent";
          if (s.path === "bfs") cls = bfsPath.has(k) ? "box-ok" : "box-accent";
        }
        if (s.mode === "dfs" && order[k] !== undefined) {
          txt = String(order[k]);
          cls = dfsPath.has(k) ? "box-ok" : "box-accent";
        }
        S.setText(cl.t, txt);
        S.setClass(cl.rect, cls);
      }
      side.forEach((t, k) => S.setText(t, s.side[k] || ""));
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
