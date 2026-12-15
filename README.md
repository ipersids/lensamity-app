[![quality-check](https://github.com/ipersids/lensamity-app/actions/workflows/quality_check.yml/badge.svg)](https://github.com/ipersids/lensamity-app/actions/workflows/quality_check.yml) [![deploy-render](https://github.com/ipersids/lensamity-app/actions/workflows/deploy-render.yml/badge.svg)](https://github.com/ipersids/lensamity-app/actions/workflows/deploy-render.yml)
_______

# Lensamity

Lensamity is an online photo journal built around taking one photo a day to capture the moments that matter. Add photos from the past week, give them a title and description, and build your own gallery. You can share your photos with other members or keep them private.

<p align="center"><img src="docs/assets/lensamity-home-page-header.png" alt="Home page" width="640" style="max-width: 100%; height: auto;"></p>

## Context

Lensamity was first built as the final project for the [University of Helsinki's Full Stack Open MOOC](https://www.helsinki.fi/en/admissions-and-education/open-university/multidisciplinary-themed-modules/full-stack). It was reviewed in [Full Stack project review #44](https://github.com/ipersids/lensamity-app/issues/44) on 19 Nov 2026 and graded with maximum credits (10 ECTS), see [Full Stack Web Development Project](https://studyinfo.fi/koski/opinnot/a5bd581014bb447ab359b0ce57df326a). The submitted version is frozen on the [`fs-submission`](https://github.com/ipersids/lensamity-app/tree/fs-submission) tag. Later changes are agentic-coding practice.

## Try it

This learning project is hosted on free plans from Render and Neon, using PostgreSQL and S3-compatible storage. Try the live website at [lensamity.onrender.com](https://lensamity.onrender.com/). The site may take a moment to load after a period of inactivity, so please wait for it to finish loading.

1. [Open the live app](https://lensamity.onrender.com/) and select **Sign up** to create an account.
2. Open the account menu and select **Add photo**. Choose a JPEG, PNG, or WebP image up to 10 MiB, then select a date within the last seven days.
3. Add a title and description, upload the photo, and open **Profile** to see your gallery.
4. Open **Settings** to edit your profile, change its visibility, or update your avatar.

Each account can have one active photo per date. You need to sign in to view profiles and photos. By default, profiles are public to signed-in members of the Lensamity community.

## Features

- Account registration with a breached-password check, login, and logout with server-side cookie sessions.
- Photo uploads with a date rule, upload completion checks, and owner-controlled deletion.
- Profile galleries with pagination and individual photo pages.
- Profile editing, public/private visibility, and avatar cropping, replacement, and deletion.
- Username and password changes, session revocation on password changes, and account deletion.
- Scheduled session cleanup and queued object-storage deletion.

## Technology and design

| Area | Tools |
| --- | --- |
| Web client | React, TypeScript, Vite, React Router, plain CSS |
| Client data | TanStack Query, Zustand, Axios |
| API | Go, standard-library `net/http`, structured logging |
| Data | PostgreSQL, pgx, sqlc, Goose migrations |
| Authentication | Argon2id password hashing, HttpOnly cookie sessions |
| Images | S3-compatible storage, presigned uploads |
| Infrastructure | Docker Compose and RustFS locally; Render and Neon for deployment |
| Checks and releases | Biome, Go formatting/vet/tests, GitHub Actions |

The browser uploads image files directly to object storage using a short-lived presigned request. The Go API manages metadata, permissions, and upload completion. See the [architecture guide](docs/architecture.md) for more about the request flow and data model.

## Documentation

| Document | Description |
| ----- | ----------- |
| [User guide](docs/user-guide.md) | Short instructions with screenshots for using the app. |
| [Architecture guide](docs/architecture.md) | Application structure, request flow, and data model. |
| [API reference](docs/api.md) | Endpoints, request and response formats, and sequence diagrams. |
| [Local development](docs/development.md) | Environment setup and commands to run the app locally. |
| [Work hours listing](docs/work-hours-listing.md) | Development log with task descriptions and total hours spent. |

## AI use

- **Course project:** I used Codex (5.5 and 6.1 Sol) and GitHub Copilot to draft documentation, learn the technologies, review code, and generate some source files.
- **After the course submission:** I use Claude Code (mostly Opus 5.5) with [Matt Pocock's skills](https://github.com/mattpocock/skills) for agentic-coding practice.
