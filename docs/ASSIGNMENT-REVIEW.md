# Assignment requirement review

Reviewed on 5 December 2026 against the uploaded **Building Back-End with Golang - Final Assignment.docx** and repository `main` at commit `909ae85dbc8259f0adcdf85d02c2a443ec17a00e`, before the deployment changes in this branch. The brief allocates 6 points to minimum requirements and 4 points to advanced requirements, but gives no points for individual rows. A defensible exact mark cannot be calculated from the document.

## Overall assessment

The implementation covers most minimum code requirements and several substantial advanced features. Full compliance is not yet established: there is no verified hosted deployment or demonstration link in the reviewed snapshot, no Elasticsearch/Redis/message queue implementation, and data authenticity and the low-volume category count require careful explanation.

Neon is PostgreSQL. The brief lists MongoDB/MySQL followed by an ellipsis rather than explicitly restricting the database engine; PostgreSQL is a reasonable interpretation. If the instructor separately mandated MySQL or MongoDB, that separate constraint would change this assessment. Docker and CI/CD are not required in this assignment brief.

## Minimum requirements: 6-point block

| Requirement | Assessment | Repository evidence / remaining action |
| --- | --- | --- |
| Modern client framework and client-server architecture | Implemented | React + Vite in `frontend`; separate Go API under `backend` |
| Go backend using a common framework | Implemented | Gin in `backend/internal/httpapi/router.go`, wired by `backend/cmd/server/main.go` |
| Database design and detailed field specification | Implemented | 10 business tables, keys, checks, SQL column comments in `backend/migrations/001_init.sql`; `docs/dac-ta-du-lieu.html` |
| At least 50 records in tables with substantial data | Mostly covered by source; cloud counts need proof | Catalog CSV has 10,000 books and 5,841 distinct author names. Seeder defaults populate the other high-volume tables. `categories` has 22 rows; explain it as a small reference table under the brief's high-volume-table qualifier, or add meaningful categories if the instructor applies 50 to every table |
| Realistic, meaningful, clear data and images | Partly supported | Book metadata and author names come from the cited goodbooks-10k catalog. Prices, stock, descriptions, user profiles, reviews and orders are generated/demo data. External cover URLs are present, but clarity and availability across the entire catalog have not been verified |
| RESTful API | Implemented | Declarative routes in `backend/internal/httpapi/routes.go`, handlers, HTTP status handling and route tests |
| Swagger or equivalent API documentation | Implemented | OpenAPI generation and Swagger UI in `backend/internal/httpapi/openapi.go`; `/swagger` and `/swagger/openapi.json`; test checks route coverage |
| Backend deployed on Render | Not established by reviewed repository | No live Render URL or deployment evidence in the original README. Follow `DEPLOYMENT.md`, then add URL, health and Swagger evidence |

## Advanced requirements: 4-point block

| Requirement | Assessment | Repository evidence / remaining action |
| --- | --- | --- |
| ERD and use-case diagrams | Present; notation can improve | `docs/diagrams/erd.png`, `usecase.png` and editable `.drawio` files. Add ERD relationship cardinalities, include `books.isbn13` from the SQL schema, and label intended use-case include/extend relationships |
| At least 10,000 varied records in key tables | Catalog confirmed in CSV; DB volume requires verification | 10,000 source book rows. Seeder defaults target 12,000 orders and 30,000 reviews. These are generated transactions/reviews; prove actual seeded counts and disclose provenance |
| GraphQL | Implemented | `backend/internal/gql/schema.graphql`, handlers/resolvers and tests; `/graphql` |
| Socket protocol | Implemented | Gorilla WebSocket hub, frontend event subscription and order/stock updates; native WebSocket satisfies a socket requirement unless Socket.IO is separately demanded |
| gRPC | Implemented | Protobuf schema, generated stubs, server, tests and `cmd/grpc-client`; Render public HTTP deployment does not itself expose the separate 9090 listener |
| Unit tests for important modules | Present | Service, REST, GraphQL, gRPC, WebSocket and utility tests. Original source has 44 top-level Go test functions, including repository integration tests that skip without `TEST_DATABASE_URL` |
| Additional testing | Present, execution must be evidenced | Playwright browser scenarios in `frontend/e2e`; real Postgres tests in `backend/internal/repository/repository_test.go` |
| Backend on AWS, GCP or Azure | No verified evidence | Render deployment meets the specifically named minimum item; Neon running on AWS is a database location, not your own Go backend deployment on AWS |
| Client deployed online | No verified evidence | Source alone does not prove a live frontend; deploy Vercel and add its URL |
| Domain pointing | No verified evidence | Add an owned/custom domain and show DNS/HTTPS. Provider subdomains are less clear evidence for this separately listed item |
| JWT authentication | Implemented | HS256 JWT issuance/validation, Bearer middleware and role checks in service and HTTP packages |
| Password hashing | Implemented | bcrypt hashing before storage, password comparison on login; hash field excluded from public user models |
| Elasticsearch | Missing | Search uses PostgreSQL `ILIKE` and `pg_trgm` indexes; these improve search but are not an Elasticsearch integration |
| Redis caching | Missing | pgx connection pooling and the in-memory test store are not a Redis cache |
| Message queue for asynchronous processing | Missing | Go channels and the in-process WebSocket hub are not RabbitMQ, Kafka or a durable broker |

## Data claims that should be precise

The original README says all 10 tables contain more than 50 real records, while its own category count is 22. It also combines genuine catalog metadata with generated operational demo data. The README change in this branch corrects those claims.

| Dataset / field group | Provenance / source-level finding |
| --- | --- |
| Book catalog | 10,000 data rows in `backend/seed/data/books.csv` |
| Authors | 5,841 distinct trimmed names in the CSV author fields |
| Book-author pairs | 13,209 distinct source book/author pairs |
| Categories | 22 data rows in `backend/seed/data/categories.csv` |
| Users | Seeder defaults generate 1,500 additional profiles plus 2 demo accounts |
| Reviews | 30,000 generated ratings/comments by default; not 30,000 verified customer reviews |
| Orders | 12,000 generated orders by default; not actual historical sales |
| Prices, inventory and catalog descriptions | Generated by seeding logic; do not present these as verified live store data |
| Cover images | External URLs; inspect loading and quality in the deployed app before submission |

There are 10 business tables plus the migration tracking table `schema_migrations`. A 50-row requirement is normally about business data, not artificially filling a migration log.

## Priority actions before submission

1. Apply the deployment fixes and deploy Render + Vercel against a populated Neon database.
2. Verify live row counts, cross-origin login, checkout, deep-link refresh and real-time updates; save evidence.
3. Keep the provenance distinction between catalog data and simulated transactions explicit. Explain the 22-category reference table.
4. Record and share the required microphone/camera product demonstration on Google Drive; include its viewer link and test public access.
5. For the remaining advanced criteria, add an owned domain and a real AWS/GCP/Azure backend deployment, then implement Elasticsearch, Redis and a broker if pursuing those items. Their exact contribution to the 4-point block is not specified.
6. Polish diagram notation and keep the ERD fields synchronized with the SQL schema.

The practical design question is which advanced features you can implement and demonstrate convincingly before the deadline. A configured but unused Redis instance, an empty Elasticsearch service, or a goroutine renamed as a queue would not establish the behavior the rubric asks for.

## Verification status

The following checks ran successfully against this branch on 5 December 2026:

| Check | Observed result |
| --- | --- |
| Full default seed on temporary PostgreSQL 17 | 10,000 books; 5,841 authors; 22 categories; 13,209 book-author pairs; 23,334 book-category pairs; 1,502 users; 30,000 reviews; 12,000 orders; 21,125 order lines; 754 cart items |
| `go test -race -cover -json ./...` with an isolated `TEST_DATABASE_URL` | All 49 top-level tests passed, including Postgres integration tests; 63 passing results when subtests are counted; no test skips |
| Render's documented build command | Built `backend/bin/server` successfully |
| `PORT=18080`, without an `HTTP_ADDR` override | Backend started on the assigned test port |
| `npm ci` and `npm run build` | Successful; built with a separate API origin, including a trailing slash to exercise URL normalization |
| `npm run lint` | Exit 0; 12 existing React warnings remain, also present before the changes |
| Actual allowed/disallowed HTTP preflights | Allowed frontend origin received 204 and its exact allow-origin header; unapproved origin received 403 |
| gRPC client against the running backend | Catalog query smoke test passed |
| Playwright against the built client on port 4173 and backend on port 18080 | All 10 browser scenarios passed; no skipped/flaky tests. Includes customer checkout, admin status changes, WebSocket updates, admin book CRUD and mobile layout |

These tests used a temporary local PostgreSQL database and local HTTP origins. They verify the application and the cross-origin browser flow; they do not establish that Neon, Render, Vercel, public TLS or DNS have been configured in your accounts. Repository tests without `TEST_DATABASE_URL` can pass while skipping the PostgreSQL integration tests. No live Neon account, Render service, Vercel project, DNS record or Google Drive demo has been created or verified by this review.
