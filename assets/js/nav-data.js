/* The curriculum: single source of truth for the sidebar, roadmap and prev/next.
   Keep each topic on one line in the order { n, slug, title, ready } (sitekit reads it). */
(function (root) {
  const GUIDE_NAV = [
    { part: "Part 0 — Start Here", phase: 1, topics: [
      { n: 1, slug: "01-setup", title: "Setup & Your First Program", ready: true },
    ] },
    { part: "Part 1 — Basics", phase: 1, topics: [
      { n: 2, slug: "02-program-structure", title: "Program Structure & Packages", ready: true },
      { n: 3, slug: "03-variables", title: "Variables, Constants & Zero Values", ready: true },
      { n: 4, slug: "04-types", title: "Basic Types & Conversions", ready: true },
      { n: 5, slug: "05-operators", title: "Operators", ready: true },
      { n: 6, slug: "06-control-flow", title: "Control Flow: if, for, switch", ready: true },
      { n: 7, slug: "07-functions", title: "Functions & Closures", ready: true },
      { n: 8, slug: "08-defer", title: "defer", ready: true },
      { n: 9, slug: "09-slices", title: "Arrays & Slices", ready: true },
      { n: 10, slug: "10-maps", title: "Maps", ready: true },
      { n: 11, slug: "11-strings", title: "Strings, Bytes & Runes", ready: true },
      { n: 12, slug: "12-pointers", title: "Pointers", ready: true },
    ] },
    { part: "Part 1B — Everyday Basics", phase: 6, topics: [
      { n: 56, slug: "56-input-formatting", title: "Printing, Formatting & Reading Input", ready: true },
      { n: 57, slug: "57-time", title: "Dates, Times & Durations", ready: true },
      { n: 58, slug: "58-recursion", title: "Recursion", ready: true },
      { n: 59, slug: "59-text-processing", title: "Text Processing: strconv, regexp & unicode", ready: true },
      { n: 60, slug: "60-sort-math-rand", title: "Sorting, Math & Random Numbers", ready: true },
    ] },
    { part: "Part 2 — Types & Design", phase: 2, topics: [
      { n: 13, slug: "13-structs-methods", title: "Structs & Methods", ready: true },
      { n: 14, slug: "14-interfaces", title: "Interfaces", ready: true },
      { n: 15, slug: "15-embedding", title: "Embedding & Composition", ready: true },
      { n: 16, slug: "16-generics", title: "Generics", ready: true },
      { n: 17, slug: "17-packages-modules", title: "Packages, Modules & Project Layout", ready: true },
      { n: 18, slug: "18-iterators", title: "Iterators & the slices/maps Packages", ready: true },
    ] },
    { part: "Part 3 — Errors", phase: 2, topics: [
      { n: 19, slug: "19-errors", title: "Errors as Values", ready: true },
      { n: 20, slug: "20-panic-recover", title: "panic & recover", ready: true },
    ] },
    { part: "Part 4 — Concurrency", phase: 3, topics: [
      { n: 21, slug: "21-goroutines", title: "Goroutines", ready: true },
      { n: 22, slug: "22-channels", title: "Channels", ready: true },
      { n: 23, slug: "23-select", title: "select, Timeouts & Tickers", ready: true },
      { n: 24, slug: "24-sync", title: "sync & atomic", ready: true },
      { n: 25, slug: "25-context", title: "context", ready: true },
      { n: 26, slug: "26-concurrency-patterns", title: "Concurrency Patterns", ready: true },
      { n: 27, slug: "27-races-leaks", title: "Races, Deadlocks & Goroutine Leaks", ready: true },
    ] },
    { part: "Part 5 — Under the Hood", phase: 3, topics: [
      { n: 28, slug: "28-memory", title: "Memory: Stack, Heap & Escape Analysis", ready: true },
      { n: 29, slug: "29-garbage-collector", title: "The Garbage Collector", ready: true },
      { n: 30, slug: "30-scheduler", title: "The Scheduler (G-M-P)", ready: true },
    ] },
    { part: "Part 6 — Testing & Quality", phase: 4, topics: [
      { n: 31, slug: "31-testing", title: "Testing", ready: true },
      { n: 32, slug: "32-benchmarks-profiling", title: "Benchmarks & Profiling", ready: true },
      { n: 33, slug: "33-tooling", title: "Tooling & Linters", ready: true },
    ] },
    { part: "Part 7 — Backend Engineering", phase: 4, topics: [
      { n: 34, slug: "34-http-server", title: "HTTP Servers & Routing", ready: true },
      { n: 35, slug: "35-json-rest", title: "JSON & REST API Design", ready: true },
      { n: 36, slug: "36-middleware", title: "Middleware", ready: true },
      { n: 37, slug: "37-databases", title: "Databases", ready: true },
      { n: 38, slug: "38-auth", title: "Authentication & Authorization", ready: true },
      { n: 39, slug: "39-config-logging", title: "Config, Logging & Graceful Shutdown", ready: true },
      { n: 40, slug: "40-caching-redis", title: "Caching with Redis", ready: true },
      { n: 41, slug: "41-grpc", title: "gRPC & Protocol Buffers", ready: true },
      { n: 42, slug: "42-messaging", title: "Queues & Messaging", ready: true },
      { n: 43, slug: "43-microservice-patterns", title: "Microservice Patterns", ready: true },
      { n: 44, slug: "44-web-security", title: "Web Security Essentials", ready: true },
      { n: 45, slug: "45-capstone", title: "Capstone: Build a REST API", ready: true },
    ] },
    { part: "Part 8 — Production", phase: 5, topics: [
      { n: 46, slug: "46-docker", title: "Docker for Go", ready: true },
      { n: 47, slug: "47-observability", title: "Observability", ready: true },
      { n: 48, slug: "48-ci-cd", title: "CI/CD & Deployment", ready: true },
      { n: 49, slug: "49-performance", title: "Performance Tuning", ready: true },
    ] },
    { part: "Part 9 — Tools & DevOps", phase: 5, topics: [
      { n: 50, slug: "50-cli", title: "Building CLIs", ready: true },
      { n: 51, slug: "51-files-os", title: "Files, OS & Processes", ready: true },
      { n: 52, slug: "52-cloud-native", title: "Go in the Cloud-Native World", ready: true },
    ] },
    { part: "Part 10 — Interview Prep", phase: 5, topics: [
      { n: 53, slug: "53-system-design", title: "System Design with Go", ready: true },
      { n: 54, slug: "54-coding-patterns", title: "Coding-Round Patterns in Go", ready: true },
      { n: 55, slug: "55-gotchas", title: "Go Gotchas & Trick Questions", ready: true },
    ] },
  ];
  // Site-wide pages outside the topic list; the sidebar links them once true.
  root.GUIDE_PAGES = { cheatsheet: true, interview: true, practice: true, project: true };
  root.GUIDE_NAV = GUIDE_NAV;
  if (typeof module !== "undefined") module.exports = GUIDE_NAV;
})(typeof window !== "undefined" ? window : globalThis);
