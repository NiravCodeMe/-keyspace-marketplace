# Release workflow

The assignment requires submission within seven days of receipt. If received December 7, December 14 is the seven-day date; confirm the actual email timestamp. Prioritize a verified runnable release and required links over additional optional features.

```mermaid
flowchart TD
  A[Unzip clean source] --> B[Install locked npm packages]
  B --> C[Build and run Docker or native Go + Vite]
  C --> D[Run backend, controller/API, browser tests]
  D --> E[Push clean source to GitHub]
  E --> F[Deploy Render free web service]
  F --> G[Verify public URL, complete purchase, CI]
  G --> H[Export full ChatGPT and VS Code agent histories]
  H --> I[Attach English CV and send actual links]
```

## Release gates

- [x] Implement required marketplace journey and backend/database.
- [x] Improve cart quote, typo matching, idempotency, auth security and UI.
- [x] Verify six Go test functions with race detector, Go vet/build, strict TypeScript, 15 frontend controller/API checks.
- [ ] Run clean `npm ci` and Vite production build on supported environment.
- [ ] Run real browser smoke test and visually verify desktop/mobile.
- [ ] Push repository; check GitHub Actions and accessibility to reviewers.
- [ ] Deploy to free Render service; verify live HTTPS URL and full purchase journey.
- [ ] Provide actual full ChatGPT and VS Code agent chat histories (not decision summary).
- [ ] Review English CV and code; insert actual links and send to internship@eneba.com.

See README for commands. Do not publish personal documents, database files or API keys to GitHub. Do not submit a placeholder URL, claim the app is deployed before verification, or send an AI-generated chat reconstruction.
