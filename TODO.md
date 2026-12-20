## High Priority
- [x] make some request_ts's null in test migrations because it is nullable
- [x] add `Create` to permitRepo
- [x] add `Get` test to carRepo
    ✓ getting a car that doesn't exist doesn't work
    ✓ getting a car that does exist with NULL fields works
    ✓ getting a car that does exist with no NULL fields works
- [x] add `Create` test to carRepo
    ✓ creating a car with any missing field doesn't work
    ✓ creating a car that already exists doesn't work
- [x] add `CreateIfNotExists` test to carRepo
    ✓ creating a car with a missing field doesn't work
    ✓ creating a car that already exists just returns that car with no error
- [x] storage/permit_repo.Create: figure out better way to convert an inserted permit `CreatePermit` type to `Permit` type. maybe with helper func, maybe with psql
- [x] create exceptions table and allow requests to create exceptional permits
- [x] make the `filter` argument to permitRepo.Search an enumerated string to disallow invalid values. or at least perform checking for invalid values
- [x] either A) remove `window` as an option for getting expired permits from repo or B) allow the api to pass in a `window` value when searching for expired permits
- [x] (DEPLOY) add DMARC records to mail server domain
- [x] (DEPLOY) make sure that traffic to parkspotapp.com or any of its subdomains doesn't redirect to the api.lasvistas.parkspotapp or lasvistas.parkspotapp on either port 80 (HTTP) or 443 (HTTPS)
- [x] (DEPLOY) remove NGINX welcome pages
- [x] (DEPLOY) set up renewal for app certificates
- [x] (DEPLOY) set up firewall on server again
- [x] (DEPLOY) change receiving email of password resets from your personal email to the email of the user
- [x] (DEPLOY) change parking days yearly limit to 20
- [x] (DEPLOY) change backend api url from api.lasvistas.parkspotapp.com to api.parkspotapp.com
- [x] (DEPLOY) add dev deploys to dev.api.parkspotapp.com and dev.parkspotapp.com
- [x] give admins the power to be able to change car colors 
- [x] auth hole: `GET /api/permit/{id}` has no ownership check, so any resident can read any permit by id
- [x] auth hole: `GET /api/resident/{id}/cars` passes the url id straight through, so any resident can list another resident's cars
- [x] auth hole: residents can `PUT /api/car` with `amtParkingDaysUsed` and reset their own car's day counter. only admins should be able to set it
- [x] auth hole: the password reset email link is just a normal access token (`createGmailMessage` calls `jwtService.NewAccess`), and `PUT /api/user/password` accepts any access token without the old password. its complecting "logged in" with "proved they own this email": a reset link is a 15 min full api session, and any stolen/borrowed session can change the password. give resets their own short-lived token type (own secret or `purpose` claim) only the reset endpoint accepts, and require the current password for logged-in password changes
- [x] increment token version on password reset
- [ ] account enumeration leak: `SendResetPasswordEmail` returns `nil` for unknown ids, but for existing ids it builds a gmail client and sends the email before responding. so (1) existing ids respond noticeably slower, and (2) a gmail failure returns 500 for existing ids while unknown ids always get 200. resident ids follow a guessable pattern, so this is practical to scan. send the email in the background so the response doesn't depend on whether or how fast it's sent; log/metric the failures instead
- [ ] account enumeration leak: `Login` returns `Unauthorized` for unknown ids before running bcrypt, so unknown ids respond much faster than wrong passwords (bcrypt is slow on purpose). for unknown ids, still run `bcrypt.CompareHashAndPassword` against a fixed dummy hash so both cases take the same time
- [x] change `models.Resident.Password` tag from `json:"password"` to `json:"-"` (like `models.Admin`) and delete `removeHash` in `api/resident_handler.go`. right now every handler returning a resident must remember to call `removeHash` first, or the bcrypt hash goes to the client. its complecting "is the response safe" with "did the caller do this step first". nothing decodes request bodies into `models.Resident` anymore (create uses `CreateResidentRequest`, edit uses `ResidentPatch`), so the tag only affects output. dont move the stripping into `app` instead: `AuthService` needs the hash from `residentService.GetOne` for bcrypt
    * DONE: `models/resident.go`'s `Password` field is now `json:"-"`. `api/resident_handler.go`'s `getAll`/`getOne`/`edit`/`create` just `respondJSON` the resident/slice directly; `removeHash` is deleted. `AuthService`/`CarService`/`PermitService` all read `Password` off the Go struct (`GetPassword()`, `residentRepo` calls), untouched by the JSON tag change.
## Mid priority
- [x] check if it makes sense to use `%w` for errors in `storage/*_repo` files
- [x] probably fix the way that car and permit repo are tied together.
- [x] moved typesafe package to models repo
- [x] make errMissingFields a typesafe.error instead of having duplicate storage.ErrMissingFields and api.ErrMissingFields
- [x] split up permits getall test
- [x] find out how to make dateFormat global
- [x] change storage.erremtpyidarg to generic errinput
- [x] make squirrel errors a new error type
- [✗] switch int64 timestamp types to uint64 (won't do)
- [x] replace "No error" assert messages in tests with "error"
- [x] remove models/errors.go
- [x] create models.NewPermit() func
- [✗] change respondJSON to respondData
- [✗] add api.error for malformed jwt
- [✗] add common sentinel errors to api package like errQuery errDecoding and return them in response
- [x] change psql int type to uint64
- [x] add much more validation to permit type
- [x] make amount of parking days a constant
- [x] figure out if to have CreateCar.ToCar(id string) func and CreatePermit.ToPermit(id int64) func
- [x] add `Create` tests to permitRepo:
    * creating a permit with a missing field doesn't work
    * creating a permit with a non-existent car works
    * creating a permit with an existent car works
- [x] rename `CreatePermit` and `CreateCar` structs to `NewPermitArgs` and `NewCarArgs`
- [x] add `started server at URL:PORT` to main message
- [x] change PORT env variable to string
- [x] created a new `api.ErrMalformed` error meant for json unmarsheling errors
- [x] change login_router instances to auth_router
- [x] make Role type lowercase.
- [x] rename permit_router funcs so that they explain that they deal w permits for consistency
- [x] add a check for the license_plate of a new car being longer than 10 (avoid database truncation)
- [x] add a check for unique resident emails
- [x] when an permit request has a license plate of an existing car, if the car object in the payload has non null make and model fields, and the existing car has null make and model fields in the database, have the make/model fields in the car object in the payload overwrite the null make/model fields in the database
- [x] remove inline executeTest funcs in permit_router test, they subtly ignore deletepermit errors and are unnecessary in the subtract funcs
- [x] add resident edit/delete functionality
- [x] make listWithMetadata not be generic. unnecessary. just use any. SOL: can't. i would have to convert each slice of structs to a slice of any to initialize listWithMetadata
- [x] maybe use embedding for the LicensePlate, Color, Make, Model fields that Car and Permit share. WONT DO. ugly and not necessary since Permit won't need to re-use any functions that will be defined for Car (like checking for empty/invalid lp/color/make/model)
- [x] remove `<file_name>_<func>` error message convention. not sustainable
- [x] probably make resident creation/deletion endpoint paths consistent (these say `account`, others say `resident`)
- [x] probably remove redundant checks for errnorows in routers that delete residents (you first check whether resident exists by using residentRepo.GetOne, and then by using residentRepo.Delete)
- [✗] add emptyID checking to getActiveDuring\* permit repo funcs as well as resident repo func: `AddToAmtParkingDaysUsed` (wont do bc this should happen at service level not repo level)
- [x] allow the edit of parking days for cars
- [x] explore mocking repos so that we don't need to worry about creating/cleaning up rows in db in and in-between tests
- [x] fix residentRepo.Update func. it won't create the SetMap correctly, it needs to dereference pointer values first
- [x] move resident,car,permit tests from `api/` to `app/`, if test does not focus on any HTTP-related logic:
- [x] make sure that service functions don't take an id argument when they can simply have the id as a field in an object argument that's also already being passed (e.g. `editPermit(desiredPermit)` is preferrable to `editPermit(id, desiredPermit)`)
- [x] remove empty StatusAsSQL functions
- [x] refactor visitor repo so that:
	1. every db query it uses is a `stmtBuilder` variable that will be global in repo files to build sql stmts
	2. move id checks to service and not handler or repo. 
	3. change `Get/GetCount` repo funcs to be more like `SelectWhere/SelectCountWhere` funcs in car\_repo/permit\_repo
- [x] add a security role that has a subset of admin role permissions
- [x] make "Domain" property of httpCookie a config value instead of a hard-coded one
- [x] use a shared testResident between app/car\_test.go and app/permit\_test.go
- [x] move `app/test_helpers.go` to storage/
- [x] remove logic inside of resetPassword auth handler that extracts a user from auth token. this logic is already done inside of api/middleware.go. to get a user in auth handler, just extract from context
- [x] maybe remove `*Repo.Reset()` functions? idk they seem dangerous. there's probably a better way to do the same thing
- [x] looks like some env keys are not named consistently. in some places i see PGPASSWORD and POSTGRES_PASSWORD refer to the same concept. i see APP_DB_PASSWORD and POSTGRES_APP_PASSWORD refer to the same concept. there may be more examples. make all consistent
- [x] add comments to ops/backup/scheduler.sh
- [✗] add resident getone functions which just wraps over resident.selectwhere (wont do: unlike car/permit's GetOne, this would just be a thin wrapper over SelectWhere with no real query-shape benefit, and the one call site with different not-found semantics (permit.go's getAndValidateResident) wouldn't even cleanly reuse it)
- [x] make CI run "kamal reboot grafana -c ops/deploy.yml" whenever something in ops/grafana changes
- [x] make CI run "kamal reboot backups -c ops/deploy.yml" whenever something in ops/backups changes
- [x] make CI run "kamal reboot prometheus -c ops/deploy.yml" whenever something in ops/prometheus changes
- [x] make CI skip pushing the backup image if nothing in ops/backups changed
- [x] add metrics for things like
  - How long does my service take to respond to HTTP requests?
    - what's the latency of permit creation requests? what about permit edit requests? what about permit deletion requests?
    - what's the latency of car creation requests? what about car edit requests? what about car deletion requests?
    - what's the latency of resident creation requests? what about resident edit requests? what about resident deletion requests?
  - How many requests my service is receiving?
  - What does the CPU/Memory utilization looks like?
  - How many permits are being created?
  - When do permits tend to be created more on a weekly basis?
  - What requests are the most popular? is it editing permits? creating permits? adding visitors? creating cars? resetting passwords?
- [x] create grafana dashboard with metrics above
- [x] add alerts for errors from the outside. not just errors that we detect in code (e.g. alerts like api.park-spot.co is down, or file wasn't created etc)
- [ ] i think the quota_ledger design needs another look. admins should be able to set a given resident's days to an exact number, instead of saying +5 days, -4 days or whatever.
- [✗] decide if we should actually follow the go convention of making errors start with Err. right now all structs that implement the app.Expected sealed interface dont start with "Err", the structs that implment ApiErr don't start with Err, and the "NotFound" error in storage doesn't start with "Err". it seems like only unexpected start with Err. maybe this is the convention we want. i dont know. just decide if to keep or to make everything start with Err.
  - decided not to. Apparently sentinel errors are the only ones that need to start with `Err`. errors that carry data as a struct dont need to. so, as-is, i'm already following convention. well, technically, errors that carry data are actually supposed to end with the word `Error`, and i dont follow that. but i think it's fine.
- [x] decide if we should:
  - add a new variant to the app.Expected sealed interface like `type InvalidFields struct { Message string }`. 
  - move the `models/validator` logic to be part of the "app" package
  - in `api/respond.go` if an error is of type `app.Expected`, and if it's specifically that variant (an `InvalidFields` struct), then render `Message`
- [x] can we get rid of `EmptyFields` in the "app" layer. like for me, this fields being unset when they should be set should be handled only in the "api" layer. and the one time that it does make sense (setPassword in app/auth.go), it should probably be an app.Expected variant
- [x] probably get rid of endoftime. this seems hacky. DECIDED: it was dead code (JSON decoding of `time.Time` already rejects years past 9999 before the validator runs), and "forever" visitor access was being faked by sending that same sentinel date from the frontend. Replaced with a real nullable `access_end` (`*time.Time` in the model, `sql.NullInt64` in storage): `nil`/`NULL` now means indefinite access, instead of a magic date.
- [x] make app expected errors a variant type. e.g. make them be defined without a message or http status. the respondError function can unpack them and decide what http status code to use and how to present it. its complecting to make all packages in the codebase think about HTTP.
- [✗] as part of making app expected errors a variant type, decide if i actually want to make storage functions return `NotFound` errors and just have them return nil. DECIDED: no. this is fragile in go. nil pointer dereference is a panic the compiler doesn't help you prevent. sentinel errors is the correct pattern.
- [x] split "is this field required?" from "is this field well-formed?" in `models/validator`. right now Create vs Edit validators differ by tweaking each regex (`^[A-Za-z]+$` vs `^[A-Za-z]*$`, `^.+@.+$` vs `^(.+@.+$|)$`) and by setting check funcs to `nil`. its complecting presence with format: every format rule is written twice per entity (and again across admin/resident for name/email), the two copies can silently drift, and you have to diff regexes character by character to see what actually differs between create and edit. write one format rule per field (license plate, color, name, email, ...), then a separate presence rule: create = these fields required, edit = only check fields that are present. `PermitService.Update` building a `models.Car` just to reuse `EditCar` is a hint that rules belong to fields, not structs
    * DONE: `app/validator_common.go` now holds shared format regexes (`nameFormatRe`, `emailFormatRe`) and two helpers: `formatIfPresent` (skips empty values) and `requireNonEmpty`. Each entity's validator file (`validator_car.go`, `validator_resident.go`, `validator_admin.go`) has one `*FormatErrors` func per entity listing its field-level format rules once, plus separate `create*Validator`/`edit*Validator` funcs that only differ in which `requireNonEmpty` calls they add. `PermitService.Update` now calls `carFormatErrors` directly with its four car fields instead of constructing a throwaway `models.Car`.
- [x] replace `storage/selectopts` with plain data. a `SelectOpt` is a func that edits a `squirrel.SelectBuilder`, so it complects *what* rows `app` wants (limit 10, search "abc") with *how* the sql gets built: `app` indirectly depends on squirrel, and a repo can't ask an option "what's the limit?", only apply it. options also mean different things per repo: `WithSearch`/`WithStatus` silently do nothing on a repo that doesn't implement `SearchRepo`/`StatusRepo` (you get every row back, no error), and `WithDateIntersect`/`WithReversed` hardcode column names (`start_ts`, `end_ts`, `id`) so they only fail at runtime on the wrong table. instead: pass plain structs (e.g. `storage.Page{Limit, Offset, Reversed}` plus per-repo filters like `models.PermitFilter{Status, Search, ActiveDuring, ...}`) and let each repo translate them to squirrel internally. then an unsupported filter is a compile error, not a silent no-op, and `selectopts` goes away. also: the max page size is enforced twice (`limitAndOffset.Dispatch` and `app`'s `getBoundedLimitAndOffset`); its a business rule, keep it only in `app`
    * DONE: added `storage.Page{Limit, Offset, Reversed}` and `models.DateRange{Start, End}`, and extended each entity's existing `models.XFilter` struct with `Search string` (and `Status`/`ActiveDuring` where applicable) instead of a new separate type. `storage.XRepo.SelectWhere` now takes `(filter, storage.Page)` instead of variadic `selectopts.SelectOpt`; `SelectCountWhere` drops paging entirely since nothing ever passed it any. Each `storage/psql/*_repo.go` gets one `applyXFilter(selector, filter)` free function that does the *entire* filter-to-SQL translation (equality fields plus search/status/date-intersect) in one call, so a caller can't half-apply it the way the old `Dispatch`/type-assertion chain let `WithSearch`/`WithStatus` silently no-op. `*StatusAsSQL` now returns an error for a status it doesn't map (was a real latent bug for `visitorStatusAsSQL`, which only ever handled `ActiveStatus`) instead of silently dropping the filter, wrapped in a new `storage.ErrUnsupportedStatus` sentinel. `app`'s 4 `GetAll`/`Get` service methods fold `status`/`search`/`residentID` into the filter param (the authz block mutates `filter.ResidentID` directly, same pattern `PermitService.Create` already used for `desiredPermit.ResidentID`), keeping only `limit, page, reversed` as separate args. `getBoundedLimitAndOffset` in `app/convert.go` is the only place page-size bounding happens now. Landed as 5 commits, one per domain (permit, car, resident, visitor) plus the shared `storage.Page`/`models.DateRange` groundwork, so `storage/selectopts` (8 files) could be deleted once the last domain (visitor) moved off it.
- [x] put authorization rules (who can do what to which resource) in one place, e.g. a table of role -> allowed actions plus one shared "does this actor own this resource" func that services call. right now they're scattered across router groups, the `authenticate` middleware (which also does role checks despite its name), and hand-written `if`s in handlers that also fill in a default `ResidentID`. its complecting the rules with control flow: "what can a resident do?" has no single answer, the same rule returns `Unauthorized` in car_handler but `BadRequest` in visitor/permit handlers, and missing checks are invisible (see the auth holes in high priority). keep authentication (bcrypt, jwt verification) in `app/` where it is
    * DONE: added `authz/authz.go`: a `role -> resource -> action -> Scope` table (`None`/`Own`/`Any`), direct from README's Authorization section, plus `authz.Owns(actorID, residentID)`. `api/auth_middleware.go`'s `authenticate` now only verifies the JWT; `api/server.go` has one authenticated route group instead of five role-gated ones. Each `app/*Service` method that's reachable over HTTP (`car.go`, `visitor.go`, `permit.go`, `resident.go`) now takes the caller's `AccessPayload` and calls `authz.ScopeFor`/`authz.Owns` itself (list/create default-or-reject a `ResidentID`; get-one/update/delete fetch the resource first, then check), always returning `app.Unauthorized`. Internal/pre-auth call paths (password reset, a permit creating its own car) go through new unexported `getOne`/`create`/`update` that skip the check, since that request was already authorized by a different means.
- [x] move gmail client setup and the reset email's headers/html out of `AuthService` into a small mailer dependency it calls (like it does with `jwtService`). its complecting "who may reset a password" with "how email is delivered and what it looks like": changing the template or leaving gmail means editing the auth service
    * DONE: added `app/mailer.go`: `MailerService` (constructed from `config.HTTPConfig`/`config.OAuthConfig`, same shape as `NewJWTService`) owns `getGmailService` and the reset email's headers/HTML, exposing one method, `SendResetPasswordEmail(ctx, toUser, resetToken)`. `AuthService` now takes a `MailerService` instead of `httpConfig`/`oauthConfig`, generates the reset token itself via `jwtService`, and hands it + the user to the mailer. `app.NewApp` wires `NewMailerService(c.HTTP, c.OAuth)` into `NewAuthService`.
- [x] refresh tokens embed a whole snapshot of `models.User`, and `AuthService.RefreshTokens` re-issues from the token's copy instead of `userFromDB`, so name/email changes never reach the token until the user logs in again. its complecting the user's identity with their data as of login time
    * DONE: `AuthService.RefreshTokens` now builds the new refresh token, the new access token, and the returned `Session.User` from `userFromDB` instead of the token's own (possibly stale) `user` param. `user` is still used for the `ID` lookup and the `TokenVersion` revocation check, but every reissued value now comes from the fresh DB row.
- [x] make `AuthService.RefreshTokens` take the raw refresh token string and verify it itself, instead of taking an already-parsed `models.User`
    * background: refreshing a session takes two checks. (1) verify the refresh token's signature, which proves *we* issued it and nobody edited the user inside it. (2) compare its `token_version` to the db, which proves it hasn't been revoked. only after both is it safe to hand out new tokens
    * today, check (1) happens in `api/auth_handler.go`'s `refreshTokens` (`jwtService.ParseRefresh`) and check (2) happens in `AuthService.RefreshTokens`. so `RefreshTokens(user)` is only safe if whoever calls it already did check (1). nothing in its signature says so; read by itself it looks like it'll issue tokens for any `User` you give it. any new caller that skips the parse step (a test, a second endpoint) would hand out sessions for a forged/unverified user
    * its complecting the function's correctness with the order of steps its caller performs. `Login` doesn't have this problem because it does all of its checks inside `AuthService`
    * DONE: `AuthService.RefreshTokens` now takes `refreshTokenString string` and calls `a.jwtService.ParseRefresh` itself as its first step, mirroring how `ResetPassword` calls `ParseResetPasswordToken`. `api/auth_handler.go`'s `refreshTokens` handler just passes the cookie value straight through; it no longer touches `jwtService` at all, so that field was dropped from `authHandler`/`newAuthHandler` (and the call site in `api/server.go`).
- [x] `ParseAccess` and `ParseResetPasswordToken` have the same latent bug `ParseRefresh` just had: if their claims shape ever changes while old tokens are still outstanding, a signature-valid token can unmarshal into a hollow, zero-valued payload with no error. fix the same way if it ever bites: reject the empty field inside the `Parse*` func itself, not its caller.
    * DONE: `ParseAccess` rejects an empty `ID` or `Role`, `ParseResetPasswordToken` rejects an empty `ID`, mirroring `ParseRefresh`'s own fix. A signature-valid token with an empty payload is an unexpected error, not a normal auth failure, so each returns its own sentinel (`ErrEmptyAccessPayload`, `ErrEmptyResetPasswordID`) instead of `Unauthorized` - `ParseRefresh` was updated to do the same (`ErrEmptyRefreshPayload`) rather than the `Unauthorized` it originally shipped with.
- [✗] read in configs using marshalling instead of using if/elseif/else logic
    * eh this is fine idc
- [x] don't force every repo struct to implement all the funcs in selectops.Repo. instead repo structs should only implement the funcs that are relevant to them
- [x] maybe use like a "get" args struct or something so that app/car.go or app/permit.go "get" functions don't have like 6 arguments (page, limit, reversed, search, residentID)
    * DONE: `search`/`status`/`residentID` were already folded into each entity's `models.XFilter` as part of the `storage/selectopts` replacement (PR #145). This covers what was left: `limit, page int, reversed bool` collapsed into a new `app.Pagination{Limit, Page int, Reversed bool}`, so `PermitService.GetAll`/`CarService.GetAll`/`VisitorService.Get`/`ResidentService.GetAll` all take `(actor, filter, pagination)`. Removes the risk of transposing two adjacent same-typed `int` args at a call site like `h.carService.GetAll(actor, filter, limit, page, reversed)`. `VisitorService.Get`/`ResidentService.GetAll` don't use `pagination.Reversed`, same as `storage.Page.Reversed` already goes unused in `resident_repo.go`.
- [x] let db constraints answer "does this exist / is this unique" instead of check-then-insert. e.g. `CarService.Create` selects the resident, then inserts the car in a separate call; if the resident is deleted in between, the insert hits the `car.resident_id` foreign key and returns a 500. its complecting correctness with timing: the check's answer is only true at the moment it's asked. have `storage/psql` recognize postgres error codes (`23503` foreign key violation, `23505` unique violation) and return storage-level expected errors (e.g. `storage.ErrReferenceNotFound`, `storage.ErrAlreadyExists`) that `app` translates (e.g. into `ResidentForCarDNE`). that also makes the extra select unnecessary. same applies to the license plate uniqueness check in `CarService.Create`. pairs with the variant-type error item above
    * DONE: added `storage.ErrReferenceNotFound`/`storage.ErrAlreadyExists` sentinels (`storage/errors.go`) and a `storage/psql` helper, `asConstraintViolation`, that recognizes a `*pq.Error`'s `foreign_key_violation`/`unique_violation` code and wraps the violated constraint's name into the matching sentinel. `CarRepo.Create` uses it on its insert's error instead of returning a bare `ErrDBExec`. `CarService.create` (`app/car.go`) dropped its pre-insert resident-existence select and license-plate-uniqueness select, translating the insert's error directly: `ErrReferenceNotFound` → `ResidentForCarDNE{}`, `ErrAlreadyExists` → `AlreadyExists{Resource: ...licensePlate}`. Since the resident check is gone, `CarService` no longer depends on `storage.ResidentRepo` at all; `NewCarService` dropped that parameter. The car's own ID-uniqueness pre-check (a separate `getOne` call, for callers that supply an explicit ID) was left as-is - out of scope for this item, and the rare TOCTOU race on it is unaffected either way. Existing tests (`TestCreate_ResidentDNE_Negative`, `TestCreate_CarRepeatLP_Negative`) already asserted the `app.Expected` variants this change now produces via the DB constraint path instead of the removed pre-checks, and passed unmodified.
- [x] probably add some logic so that car creation and day adding are rolledback if any of the repo functions to create a permit fail
    * DONE: `PermitRepo.Create` (`storage/permit_repo.go`/`storage/psql/permit_repo.go`) now takes a `storage.PermitCreationPlan` (`NewCar *models.Car`, `ExistingCarID string`, `Permit models.Permit`, `PermitLength int`) instead of a bare `models.Permit`, and does the whole sequence - insert the new car if there is one, add days to both resident and car if `AffectsDays`, insert the permit - inside one `*sqlx.Tx`, rolling back on any failure. `app/permit.go`'s `populatePermitCarFields` is now `buildPermitCreationPlan`: same business decisions (reuse vs. create a car, validate it) as before, but it only reads and validates, never inserts - the "create new car" branch calls `createCarValidator` directly instead of `s.carService.create`, since the actual insert now happens inside `PermitRepo.Create`'s transaction. `PermitService`'s fields/constructor are unchanged; `Create` just calls `s.permitRepo.Create(plan)` with the field it already had. Two earlier attempts at this were rejected first for a code-convention issue, then for a layering one (a `storage.Database.WithTx(func(TxRepos) error) error` that had `app` hand `storage` a closure driving transaction-bound repos in a caller-chosen order - exactly the "hand the callee a function that edits its own internals instead of plain data" anti-pattern). This version needed no `dbDriver`/transaction-bound-repo abstraction at all: `PermitRepo`'s own `*sqlx.DB` can `Beginx()` just as well, and two small private helpers (`insertCarInTx`, `insertPermitInTx`) do the car/permit inserts against the `*sqlx.Tx` directly, mirroring `quota_ledger_repo.go`'s existing style for its own multi-statement atomic writes. The old bare `PermitRepo.Create(models.Permit) (int, error)` was removed outright (dead code, zero other callers) rather than kept alongside for symmetry. Scoped to permit *creation* only - `PermitService.Delete` stays non-atomic, and generalizing this to cars/residents/visitors is the broader item below.
- [x] remove race conditions. e.g. make each request to create/delete/update a permit an atomic transaction
  - [x] same for cars
  - [x] same for residents
  - [x] same for visitors
    * DONE: went domain by domain (permit, then car, then resident, then visitor), fixing whatever each domain's create/update/delete actually needed instead of building one generalized mechanism up front:
    * permit: `PermitRepo.Create` takes a `storage.PermitCreationPlan` and does car-insert + day-adjustments + permit-insert in one `*sqlx.Tx` (above item). `PermitRepo.Delete` now takes the full `models.Permit` and does the permit-delete + both day-subtractions in one `*sqlx.Tx` too - same failure mode as creation, just on the way out; the car-subtraction's old `errors.Is(err, storage.ErrNotFound)` tolerance turned out to be already-dead code (a plain `UPDATE` against a missing id just no-ops), so it needed nothing special once inside the tx. `PermitService.Update` never needed this - it's one write, no side effects. Also fixed, while in `PermitService.Delete`: it fetched via `s.permitRepo.GetOne(id)` instead of `s.getOne(id)`, so a missing permit returned a 500 instead of 404 - added a failing regression test first, then the one-line fix, as two separate commits.
    * car: `Create` was already fixed by the item above. `Update` had the identical check-then-write race for license-plate uniqueness that fix never touched - `CarRepo.Update` now runs its error through `asConstraintViolation` too, and `app/car.go`'s `Update` drops its pre-check select. `Delete` never had a race to begin with.
    * resident: `Create` had two pre-checks - `resident.id` (backed by a real `PRIMARY KEY`, fixed the same way as car) and `resident.email` (not backed by any constraint at all). Decided to add migration `000004_resident_email_unique` (`UNIQUE (email)`) rather than leave email uniqueness as a soft, racy, inconsistently-applied check - checked the seed data for existing duplicates first (none), though that can't rule out production data, which is on whoever merges this to confirm. Once both are real constraints, one `Create` call can violate either one, and there's no clean way to tell them apart after the fact (the sentinel carries no structured data, and `resident.id` has two possible constraint names because it's declared as both `PRIMARY KEY` and `UNIQUE`), so `Create`'s conflict error collapsed to one generic `AlreadyExists{Resource: "a resident with this ID or email"}` instead of two specific ones. `Update` only ever touches `email` (patches never set `id`), so no such ambiguity there - `ResidentRepo.Update` got the same `asConstraintViolation` treatment, caught specifically because adding the email constraint gave `Update` a brand new way to fail (previously, updating to a duplicate email just silently succeeded) that would've shipped as a raw 500 if not caught before calling this item done. `ResidentRepoMock` (the one place in this codebase using a mock instead of the real sandboxed DB) needed the same enforcement added by hand for both `Create` and `Update`, or its tests would've silently diverged from real DB behavior.
    * visitor: no race existed because no check existed at all - `VisitorService.Create` never checked resident existence, racy or otherwise, so a deleted-but-still-tokened resident creating a visitor hit the `resident_id` FK raw. Added `asConstraintViolation` to `VisitorRepo.Create` and a new `ResidentForVisitorDNE{}` variant. `Update` doesn't exist as a feature for visitors at all (despite `authz` and the README implying it does) - flagged, not built, out of scope here. Added `app/visitor_test.go`, the first app-level test file for visitors.
    * not done, by design: generalizing the transaction mechanism itself (the `dbDriver`/`sqlGetter` pattern) beyond the two call sites that actually needed it (`insertCar`/`insertPermitInTx` reused via `sqlGetter`). Two earlier attempts at the permit-creation piece were rejected for building more of that machinery than any single call site needed; every fix after that turned out not to need it at all.
- [x] collapse `CarService.Update`/`ResidentService.update`/`PermitService.Update`'s separate `Update` call + `getOne` call into one round trip, via a `RETURNING` clause on the `UPDATE` statement (same trick `insertPermitInTx`/`insertCarInTx` already use for inserts). same pattern in all three today, so do all three together rather than just one, or they stop being consistent with each other.
- [✗] make `CarService.Delete` and `VisitorService.Delete` only make on database query: Delete. no get one. the "getOne" calls are actually needed to check auth
- [x] make `AdminService.Update` do only one database query: `Update` which returns the admin. no get one
- [x] make `VisitorService.Create`, `AdminService.Create`, and `CarService.Create` only make one database query. no get one, and no re-constructing with arguments
- [x] make `PermitService.Create` not have the following race conditions
  - time of check of whether a resident has two active permits is different to time of insertion
  - time of check of whether a resident has enough days is different to time of insertion
  - time of check of whether a car has an overlapping permit is different to time of insertion
- [ ] (maybe) maybe make it so that the check of whether a resident has unlimited days happen in "app" again, instead of having it happen at time of insertion. its safe to do this is because there is no database operation that could happen in between the "resident has unlimited days" check and the "insert permit" operation, that would make the "insert permit" operation an invalid operation. e.g. even if this worst-case scenario happened:
  - request `A` to change a resident from unlimDays=true to false
  - in parallel, request `B` to create a permit for that resident
  - `B`: checks the `unlimDays`, sees true
  - `A`: switch `unlimDays` switched from true to false
  - `B`: insert permit
  it doesn't really matter. this would be the same exact result in the database if both operations happened sequentially. Specifically if request `B` happened, and once it's done, request `A` happened. doing this might make repo code less complicated. why have something live in the storage layer when it can live in the app layer? honestly not sure. perhaps it's better as-is. decide first.
- [ ] make the `Create` function in `app/permit.go` send a variant type to `permit_repo.Create()` like `ExistingCar{ID: "..."} | NewCar{LicensePlate: "...", Color,...}`. instead of making it check `plan.Permit.CarID` for emptiness
- [ ] make the `createPermit` function in `api/permit_handler.go` send a variant type to `permitService.Create()` like `ExistingCar{ID: "..."} | NewCar{LicensePlate: "...", Color,...}`. instead of making it check `Permit.CarID` for emptiness
- [ ] right now there could be this worst-case scenario:
      - request `A` comes in to create a car with license plate `ABC`
      - request `B` comes in to create a permit for license plate `ABC`
      - `B` checks if car exists, it sees that it doesn't
      - `A` creates car
      - `B` creates car before creating license plate but then fails because it sees that car already exists
      thinking of just moving this logic (which checks if a given car already exists) into `Create()` function in `storage/psql/permit_repo.go`. that way, it can happen atomically with permit creation. small consideration: if the "app" package receives a `desiredCar` where `{CarID: "", LicensePlate: "ABC"...}`,it's possible that a car with license plate `"ABC"` already exists in the database. if so, then it wouldn't make sense for "app" to validate the fields of this `desiredCar` because no new car would be created. Presumably the associated car was already vetted. However, since this TODO item would be removing the logic of querying the database, the "app" code can't know. so i'm deciding as a rule that if "`permitService`" ever receives a `desiredCar` without a `CarID` but every other field, it should validate the entire car, assuming the worst - that the car would be created. better for it to be wrong and validate fields that wouldn't even be used, than for it to not validate when it should've because the car is being created.
- [ ] probably make repo functions free functions that can call eachother
- [ ] make emails from uptime actually page me to wake me up in the middle of the night
- [ ] figure out some way to trigger a banner on parkspot if it seems like it is down or having an incident
- [ ] call james to figure out how we can give security a way to determine whether its true that the app is up or down
- [x] start using require in resident\_test
- [✗] move visitor tests from `api/` to `app/`, if test does not focus on any HTTP-related logic. wont do: nothing to move
- [✗] probably use docker-compose to initialize test container in app/test\_helpers.go. right now, each test creates its own throwaway docker container on its own port. this allows the tests of multiple packages to run in parallel. if we use docker-compose, they will all collide on the same port
- [ ] switch from BIGINT to TIMESTAMPTZ
- [ ] persist last sign-in time for residents/admins (e.g. `last_sign_in_at` on `resident`/`admin`, updated on login) for security monitoring and audit purposes
- [x] remove prodmigration stuff from makefile and add a new entry entrypoint to this project that runs go-lang migrate internally. that way whatever server runs this doesn't need to have the golang-migrate binary
- [ ] a permit being created in the middle of a container being evicted because of a new deployment, will follow-through being created
- [ ] (DEPLOY) switch the Postgres accessory's storage in `ops/deploy.yml` from a bind-mounted directory to a named Docker volume -- not urgent, the bind mount already persists data correctly; this is a portability/permissions nicety, not a data-loss risk. Requires copying the real data into the new volume before any reboot that uses it, or the accessory would boot against an empty volume. See specs/003-automated-deployment-pipeline/tasks.md T030.
- [ ] (DEPLOY) before ever bumping the Postgres accessory's pinned image tag in `ops/deploy.yml`, verify the upgrade path first. A minor/patch bump (e.g. `17.6` -> `17.7`) is safe to just reboot. A major bump (e.g. `17.x` -> `18.x`) is not -- Postgres refuses to start a newer major version against an older major version's on-disk data, you'd need `pg_upgrade` or a dump/restore first. Never tested either path for real yet. See specs/003-automated-deployment-pipeline/tasks.md T031.
- [ ] (DEPLOY) the backup accessory's `scheduler.sh` fails silently right now -- if `backup.sh` exits non-zero, it logs one line to stderr (visible via `docker logs backup`) and just waits for tomorrow; nothing notifies anyone, you'd only find out by checking the container's logs by hand.
- [x] (DEPLOY) consider a dead-man's-switch ping (e.g. healthchecks.io, free tier) from inside `backup.sh` on success -- catches the backup accessory not running at all (container stopped, image failed to pull, etc.), not just a failed run, which a self-reported Slack alert from inside the container can't catch since it depends on the container running in the first place.
- [x] (DEPLOY) `ops/backup/Dockerfile`'s image (the backup accessory) isn't built or pushed anywhere yet. Kamal accessories only ever `docker pull` a pre-existing image, never build one locally -- so `kamal setup`/`deploy` will fail to pull `ghcr.io/dannyvelas/parkspot-backup:latest` until something builds and pushes it, most likely `.github/workflows/deploy.yml` alongside the main app's image. Not wired into CI yet. DONE: added as a step in `.github/workflows/deploy.yml`, before `kamal deploy`.
- [ ] (DEPLOY) wire `reserved_ip_id` directly onto `vultr_instance.server` in infra's `modules/server/main.tf`, so a future VM replacement automatically comes up on these same addresses. The server's v4 and v6 addresses are already converted to Vultr Reserved IPs (tracked as `vultr_reserved_ip.main_v4`/`main_v6`), but setting `reserved_ip_id` on the instance itself forces a one-time replacement of the instance (that argument is `ForceNew`), which would wipe the Postgres data currently on the VM's root disk. Do this at the same time as moving Postgres off the root disk (block storage or managed Postgres), so both land in the same deliberate instance swap instead of two separate disruptions.
- [x] split seed-data migrations (000002-000006) out of `migrations/` into a separate seed script/target, so `migrations/` is schema-only. this would let `storage/psql/database.go`'s `CreateSchemas` call the plain, un-special-cased migrate path instead of skipping specific files, and would let `.prodmigrations`/`migrate_prod_up_step` retire too, since prod could then just run every migration normally
- see if we should do what demi-backend does where we don't have duplicates of storage / models data types.
- see if there are any other differences to demi-backend.
- make front-end be SPA because it doesn't need the complexity of SSR
- make the front-end use RPC and be in the same repo as backend
## Testing
- [✓] add test that resident can have two active permits at one time, but no more
- [✓] (fix) make sure that when a resident is creating a car via a new permit with a repeat license plate, that there is an adequate warning returned that's not 500 internal server error
- [ ] (api test) add a test to make sure that security aren't allowed to delete, create, or edit, cars, residents, or permits. but they are allowed to see them
- [ ] (app test) make sure that when a resident is creating a car via a new permit with a repeat license plate, that there is an adequate warning returned that's not 500 internal server error
- [ ] (app test) make sure that a resident cannot delete another residents cars
- [ ] (app test) make sure that the authService.ResetPassword function works
- [ ] (auth handler test) that reset password function works
- [ ] (auth handler test) make login test functions table-driven
- [ ] that a permit can't be created if there's another
- [ ] add test to make sure residents can't create exception permits
- [ ] add test to make sure that residents can't make an API request to create a permit for another person
- [ ] add test to make sure that a permit from yesterday to today is counted as active today
- [ ] add test to make sure that a permit from today to tomorrow is counted as active today
- [ ] add test to make sure that a permit using a previously created car won't error out, even if that car has missing fields
- [ ] add a test to make sure that requests to change a car's amount of days work
- [ ] add a test to make sure that edits to permits work
- [ ] add `getAllVisitors` testing to visitor\_router
- [ ] when deleting permits, make sure a resident is never set less than 0 days
- [ ] make sure that residents can't make an API request to see someone elses permit
- [ ] make sure that residents can't make an api request to edit someone elses car
- [ ] add check to make sure permit request start date is not in past
- [ ] make sure residents can't create visitors with a start date in the past
- [ ] (app test) make sure that permit creating doesn't add days to resident or car if resident has unlim days
- [ ] (app test) make sure that permit creation does add days to resident and car if resident does not have unlimited days
- [ ] (app test) make sure that cars are created correctly when a person chooses to add a new car when creating a permit 
- [ ] (handler test) make sure an edit resident request cannot change passwords
- [ ] (app test) make sure that resident fields cant be updated with invalid values
- [ ] (app test) add check that contractors can't stay until forever and can stay only for (x) days
- [ ] (repo test) add a test to make sure admin get one works
## Low priority
- [x] change error format to be filename.func so that only errors are separated by :
- [x] prepare limit and offset with squirrel, or at least make sure that its okay to not prepare them
- [x] change the string phrasing in storage.ErrMissingFields
- [x] add test to check that in car.CreateIfNotExists, creating a car that doesn't exist works
- [x] probably remove the return from `StartServer` function
- [x] start replacing time.Parse(str) with non-errorable time.Date(...) for brevity in permit\_repo\_test
- [x] add dateFormat to golang config
- [x] make routing its own thing in `api/`
- [x] update getoneadmin with sqlx semantics (use get instead of query.scan)
- [x] rename `limit` query parameter to `limit`
- [x] make CORS / acceptCredentials=true options only for dev and not prod environment if they're not necessary in prod. (cors and acceptCredentials=true is necessary in prod. CORS allows a front-end URL to send a request to the API URL, when they're different domains. acceptCredentials is necessary for the server to be able to read the cookie that comes with the request. [Ref here](https://web.dev/cross-origin-resource-sharing/). But, you can make the CORSALLOWEDORIGINS env variable a specific URL in prod, which makes it safe and appropriate)
- [x] change `username` instances to `id` for consistency
- [x] think of a way to define the resident regex once
- [✓] 500 errors come up when an account exists and the email is malformed. it would probably be better if the response was just: "if this account exists, password reset instructions have been sent to the email sent associated with this account". otherwise, a hacker could technically determine whether accounts exist 
- [✓] do proper status checking in permit_router_test (not just suite.Equal(http.StatusOK, statusCode)) but an actual if check that returns the error response error message
- [✓] make a `/visitors` endpoint return all resident visitors if an admin made the query and only a resident's visitors, if that resident made the query. same goes for `permits/*`
- [✓] change the way that the code connects to postgres from being a bunch of variables to just being a DATABASE\_URL. (start using .env variable and add it to .env.example)
- [✓] maybe use an interface like { GetOne(), SetPasswordFor() } in the auth_router. this might be better than making if statements where one branch does admin.GetOne(...) and the other does resident.GetOne(...) with redundant error checking logic
- [✓] remove constants from config files, just put them inline
- [✓] remove NewPermitArgs NewCarArgs from models. i'd rather send the args individually from the router to the repo, than have a bunch of functions like permitReq.toNewPermitArgs(args...) or newPermitArgs.ToPermit(args..)
- [✓] move all the business logic that routing funcs currently do into a new services package
- [✗] remove `highestVersion` variable from migrator.go (wont do bc dne anymore)
- [✗] make sure only residents can change their password (now that the reset password endpoint will be merged with the editResident endpoint) (wont do bc this isn't the case)
- [x] probably remove getters from config files, too verbose, not much benefit (it makes sense in theory but not in practice. when are you really going to accidentally override a config value? the answer is probably never)
- [ ] add expiration JWT time to constants
- [✗] make python script also generate down migration file 
- [✗] make python script add line to `migrations/000001_schemas.down.sql` to drop table
- [ ] add logging when a non-null empty string is read from db (aka when NullString.Valid is true but NullString.string == '')
- [ ] explore using validator
- [x] fix respond.go. it doesn't actually set response at 500 when JSON encoding fails
## Maybe going to do
- [✗] whether i should make empty-field checking a decorator in repo functions
- [✗] add `Validated<model-name>` type to prevent redundant calls to `<model-name>.Validate`. hard because everything coming out of the db won't be able to be of this type. (now, models types are validated by default)
- [x] change the argument that goes into permitRepo.Create func. rn it is a CreatePermit which has a CreateCar inside of it. but the CreateCar doesn't get used. so change it to a form of CreatePermit that doesn't have a CreateCar.
- [x] remove `admin/` and `resident/` prefix for adminonly and residentonly routes, respectively, since there are many routes that are shared between both
- [x] whether i should put all routing funcs in one file. or maybe put the admin/ routing funcs in api/admin
- [✗] remove `json` tags from models, since that is an api concern? (won't do, json tags are needed when returning Permits)
- [✗] make exceptionReason, make, and model, nullable pointer strings (won't do, there's no necessary distinction between an empty value and a null value for these fields)
- [✗] implement double-submit tokens
- [✗] whether to change carID to UUID type
- [✓] difference between using byte[8] for residentID for just string
## Not gonna do
- [✗] make models.Permit `make` and `model` fields nullable
    * it's probably fine: their existence as an empty string communicates their non-existence. there is no way that an empty string will ever be communicated as a valid existing value.
    * we could add the "omitEmpty" flag to the json tag if we ever wanted to distinguish. but that's not necessary now. this would only be nice for consistency reasons if we had future fields that could are nullable and did have valid empty values like `amtCars` (does 0 mean that there are no cars or that this field was never set?). but, that's not the case now.
- [✗] change all `id` fields in database to be actually `<model-name>_id`. not necessary. the way it is now is consistent (all database models have `id`, storage models have `<modelName>ID` and regular models have `ID`.) 
- [✗] Validate repo func decorator that could be defined in `models`
- [✗] make models.<model-name> struct fields private so that `models.<model-name>{}` initializations outside of `models` package can be prevented
- [✗] change car to not be embedded in storage.permit for consistency with models schema
- [✗] add a test to check that any combination of missing fields doesn't work when creating a car
- [✗] maybe make carRepo, permitRepo, adminRepo, ... fields on `storage.Database` and make all the receiving funcs of those repos receivers of storage.Database. that way repo funcs can easily call repo funcs of a different model
- [✗] make insert repo functions actually query the inserted values from the database instead of just returning their arguments. also test that the values are the same
- [✗] change WHERE db stmts in car_repo to be like `WHERE license_plate = ..` and not `WHERE car.license_plate = ...` same thing for `car.id`
- [✗] add a list of colors to use as a dropdown
- [✗] use type aliases for `models` datatype fields like LicensePlate Make, model, AddToAmtParkingDaysUsed, ..StartDate.., etc (this would prevent passing a licensePlate (string) as a `Make` (also string) argument accidentally
- [✗] move `migrations/` dir inside of `storage`
- [✗] make routing handlers receivers off of an injected struct (like in storage) to avoid func name conflicts
- [✗] delete Car.GetOne if it's not going to be used. it is used
## Conventions
- [ ] add CONVENTIONS doc and mention in it that the storage models use <model-name>ID for id fields
- [ ] mention in conventions that the error msg is `file_name.func_name: error: wrapped-error`. func name and wrapped-error are optional wrapped-error will be %v if it's a 3rd party error and %w if its an error defined within this code
- [ ] move comment about // check that they're equal not using suite.Equal because... to CONVENTIONS.md
