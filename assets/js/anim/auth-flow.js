/* Topic 38: register → hash; login → compare → token; request → verify → role check → 403 vs 200. */
GuideAnim.register("auth-flow", () => {
  const S = GuideAnim.S;
  const svg = S.svg(680, 320, "A client, an API and a user table: registering stores a hash, logging in issues a token, and requests are checked for identity and role");

  const client = S.rect(svg, 20, 90, 110, 90, "box");
  S.text(svg, 75, 112, "client", "t-head");
  const clientT = S.text(svg, 75, 150, "", "t-small");
  const api = S.rect(svg, 250, 60, 190, 150, "box");
  S.text(svg, 345, 82, "API", "t-head");
  const apiT1 = S.text(svg, 345, 120, "", "t-small");
  const apiT2 = S.text(svg, 345, 140, "", "t-small");
  const apiT3 = S.text(svg, 345, 160, "", "t-small");
  const db = S.rect(svg, 540, 90, 120, 90, "box");
  S.text(svg, 600, 112, "users table", "t-head");
  const dbT = S.text(svg, 600, 140, "", "t-small");
  const dbT2 = S.text(svg, 600, 158, "", "t-small");
  const reqA = S.arrow(svg, 132, 120, 248, 120, "accent");
  const resA = S.arrow(svg, 248, 160, 132, 160, "accent");
  const resR = S.arrow(svg, 248, 160, 132, 160, "red");
  const dbA = S.arrow(svg, 442, 135, 538, 135, "");
  const msgReq = S.text(svg, 190, 46, "", "t-small");
  const msgRes = S.text(svg, 190, 180, "", "t-small");
  const note = S.text(svg, 20, 270, "", "t-accent", "start");
  const note2 = S.text(svg, 20, 292, "", "t-small", "start");

  const st = [
    { req: "POST /register", api: ["hash = argon2id(pw, salt)", "never store the password", ""], db: ["asha", "$argon2id$…"], dbOn: true, res: "201", n: ["register: store a slow, salted HASH, not the password", "a leaked table then costs attackers years per password"] },
    { req: "POST /login", api: ["load hash for asha", "recompute & compare", "(constant time)"], db: ["asha", "$argon2id$…"], dbOn: true, res: "", n: ["login: hash the attempt with the stored salt and params", "compare in constant time"] },
    { req: "", api: ["match → issue token", "session ID or JWT", "exp in 15 min"], db: ["asha", "$argon2id$…"], res: "token", client: "token", n: ["success: hand back a session cookie or a signed JWT", "short-lived; refresh tokens or sessions extend it"] },
    { req: "GET /tickets", reqTok: true, api: ["verify signature/session", "→ user asha, role support", "allowed"], res: "200", client: "token", n: ["each request: authenticate (who?) then authorize (allowed?)", "no token or a bad one → 401"] },
    { req: "DELETE /users/9", reqTok: true, api: ["user asha, role support", "needs role admin", "denied"], res: "403", bad: true, client: "token", n: ["known user, missing role → 403 Forbidden", "401 = not authenticated; 403 = not permitted"] },
  ];
  const steps = [
    { caption: "<b>Registration:</b> the server hashes the password with a deliberately slow, salted algorithm (argon2id or bcrypt) and stores only the hash. Hashing is one-way, unlike encryption, so not even the server can recover the password." },
    { caption: "<b>Login:</b> load the user's stored hash, hash the submitted password with the same salt and parameters, and compare in constant time. Return the same error for \"no such user\" and \"wrong password\"." },
    { caption: "On success the server issues proof of identity: a random <b>session ID</b> in an <code>HttpOnly; Secure; SameSite</code> cookie, or a signed <b>JWT</b> with a short expiry." },
    { caption: "Every request is <b>authenticated</b> (verify the session or the JWT's signature and expiry), then <b>authorized</b>: does this user's role allow this action? Missing or invalid credentials get <b>401</b>." },
    { caption: "A valid user without the needed role gets <b>403 Forbidden</b>. Authorization checks belong on the server for every request. Hiding a button in the UI is not access control." },
  ];
  return {
    svg,
    steps,
    render(i) {
      const s = st[i];
      S.show(reqA, !!s.req); S.setText(msgReq, s.req + (s.reqTok ? " + token" : ""));
      const showRes = !!s.res;
      S.show(resA, showRes && !s.bad); S.show(resR, showRes && !!s.bad);
      S.setText(msgRes, s.res);
      S.setClass(msgRes, s.bad ? "t-red" : "t-small");
      S.setText(apiT1, s.api[0]); S.setText(apiT2, s.api[1]); S.setText(apiT3, s.api[2]);
      S.setClass(api, s.bad ? "box-red" : "box-accent");
      S.show(dbA, !!s.dbOn);
      S.setText(dbT, s.db ? s.db[0] : ""); S.setText(dbT2, s.db ? s.db[1] : "");
      S.setText(clientT, s.client ? "holds: " + s.client : "");
      S.setText(note, s.n[0]); S.setText(note2, s.n[1]);
    },
  };
});
