# TO-DO

## Shit Code

### Fix broken scraping

Currently scraping is non-functional both due to IP blocking and HTTP missmatch
For more info: research "http.Client HTTP2 vs HTTP1.1" or similar

- [x] so fix it
- [ ] also 'Add exported browser cookies to request' (questionably needed)

Update: general request-making was very prone to blocking. As such:

- [ ] Use the same session cookies between requests
  - [ ] renew after some requests/some time
- [ ] Match request info with TLS
- [ ] request Skelbiu with full URL instead of only requested query
  - [ ] Check how empty query params are done by Skelbiu

### Unify/standardize codebase

- [ ] setting default values (env > hardcoded)
  - [x] hardcoded value naming convention
  - [x] unified place to put hardcoded vals
  - [ ] accept more vals from env (possibly add 'optional' section to `.env.example`)

## Improve user experience

### More binary executable tools

~~Currently only have the ability to run server, everything else is done externally~~

Server-facing UX SHOULD be simple and minimalistic.
Ideally, usage should be:

- config stays in `.env` file:
  - supply a `.env.example` file as documentation (possibly add 'optional' section to `.env.example`)
  - if no `.env` exists, fall back defaults in the programs
  - else, use `.env`
- tools accessible via flags (e.g. `--version`, `--port`)

**Actual TODO:**

- [x] Rename binary to something like `skelbiu-api`
- [ ] add tools
  - [ ] run - start serving traffic
  - [ ] *MAYYYBE* add `man` documentation
- [ ] add flags
  - [ ] standard UNIX flags such as `--version`, `--help`, etc.
  - [x] override ENV variables (just use standard Bash `VAR=VALUE`)

### Better release system

- [x] Generalize compilation in Makefile
- [x] ~~Remove Pascal code in installer script~~ Installer removed as a whole
- [ ] Add rolling release
  - [ ] Implement a CI/CD-like pipeline in GitHub, possibly with GitHub Actions

### More standard API interface

>[!IMPORTANT]
> Only release API changes as part of v2.0

- [ ] Make API use skelbiu url names, not Go struct fields
- [ ] Port functionality added to skelbiu.lt (e.g. 'verified-only' sellers)

## Proper backend deployment

- [x] ~~Add better compatibility on Linux servers (maybe make it a systemd daemon service)~~ Containerized
- [ ] Add graceful shutdowns for server (test with compiled executable)
- [ ] Add handling for network interruptions by starting server again automatically (could be solved with systemd)

## Industry standards / security

### API keys / auth

Research standard API security and implement auth of some kind

Look into:

- [ ] generating free API keys
- [ ] rate limiting on said free keys
- [ ] idk

### DB

Store auth stuff in PostreSQL

### License

- [ ] decide on what license to use
- [ ] implement license in project + GitHub

<!-- Make sure license makes me sound better :) -->
