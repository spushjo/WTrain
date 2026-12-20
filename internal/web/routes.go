package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/controller"
)

// Scope is who may call a route (04-api.md, "Authentication and scopes").
type Scope string

const (
	ScopePublic  Scope = "public"
	ScopeRead    Scope = "read"
	ScopeWrite   Scope = "write"
	ScopeSession Scope = "session"
	ScopeAdmin   Scope = "admin"
)

// Route is one entry of THE route registry (ADR-0015); Path is relative to the base path and
// writes parameters as 04-api.md does ({id}).
// Status is the success status, 200 when zero.
type Route struct {
	Method   string
	Path     string
	Scope    Scope
	Handler  gin.HandlerFunc
	Request  any
	Response any
	Status   int
	Summary  string
}

// Routes is THE route registry: Gin, the OpenAPI document and the frontend types are built from it.
func Routes(o Options) []Route {
	cookies := sessionCookies(o)
	return []Route{
		{
			Method: http.MethodGet, Path: "/healthz", Scope: ScopePublic,
			Handler:  controller.Healthz(o.Version, o.SchemaVersion),
			Response: apitypes.Health{},
			Summary:  "Report that the service and its database are up",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/openapi.json", Scope: ScopeRead,
			Handler: controller.OpenAPI,
			Summary: "This OpenAPI 3.1 document",
		},
		{
			Method: http.MethodPost, Path: "/api/v1/auth/login", Scope: ScopePublic,
			Handler: o.Throttle.Guard(controller.LoginUsername, controller.Login(o.Auth, cookies)),
			Request: apitypes.LoginRequest{}, Response: apitypes.Me{},
			Summary: "Log in and start a browser session",
		},
		{
			Method: http.MethodPost, Path: "/api/v1/auth/logout", Scope: ScopeSession, Status: http.StatusNoContent,
			Handler: controller.Logout(o.Auth, cookies),
			Summary: "End this browser session",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/auth/me", Scope: ScopeSession,
			Handler:  controller.Me(o.Auth),
			Response: apitypes.Me{},
			Summary:  "The signed-in owner and this session's CSRF token",
		},
		{
			Method: http.MethodPut, Path: "/api/v1/auth/password", Scope: ScopeSession, Status: http.StatusNoContent,
			Handler: controller.ChangePassword(o.Auth),
			Request: apitypes.ChangePasswordRequest{},
			Summary: "Replace the password; every other session of the owner ends",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/auth/sessions", Scope: ScopeSession,
			Handler:  controller.ListSessions(o.Auth),
			Response: apitypes.AuthSessionList{},
			Summary:  "The owner's live browser sessions, marking this one",
		},
		{
			Method: http.MethodDelete, Path: "/api/v1/auth/sessions/{id}", Scope: ScopeSession, Status: http.StatusNoContent,
			Handler: controller.RevokeSession(o.Auth),
			Summary: "End one browser session of the owner",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/profile", Scope: ScopeRead,
			Handler:  controller.GetProfile(o.Profiles),
			Response: apitypes.Profile{},
			Summary:  "The owner's account and preferences",
		},
		{
			Method: http.MethodPatch, Path: "/api/v1/profile", Scope: ScopeAdmin,
			Handler: controller.PatchProfile(o.Profiles),
			Request: apitypes.ProfilePatch{}, Response: apitypes.Profile{},
			Summary: "Change the time zone, units, locale, theme or accent, or finish setup",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/tokens", Scope: ScopeAdmin,
			Handler:  controller.ListTokens(o.Tokens),
			Response: apitypes.ApiTokenList{},
			Summary:  "The owner's API tokens, revoked ones included, newest first",
		},
		{
			Method: http.MethodPost, Path: "/api/v1/tokens", Scope: ScopeAdmin, Status: http.StatusCreated,
			Handler: controller.CreateToken(o.Tokens),
			Request: apitypes.CreateTokenRequest{}, Response: apitypes.CreatedToken{},
			Summary: "Create an API token; the response is the only time the token is shown",
		},
		{
			Method: http.MethodDelete, Path: "/api/v1/tokens/{id}", Scope: ScopeAdmin, Status: http.StatusNoContent,
			Handler: controller.RevokeToken(o.Tokens),
			Summary: "Revoke an API token",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/exercises", Scope: ScopeRead,
			Handler:  controller.ListExercises(o.Exercises),
			Response: apitypes.ExerciseList{},
			Summary:  "The owner's exercises by name; archived ones only with include_archived=true",
		},
		{
			Method: http.MethodPost, Path: "/api/v1/exercises", Scope: ScopeWrite, Status: http.StatusCreated,
			Handler: controller.CreateExercise(o.Exercises),
			Request: apitypes.ExerciseCreate{}, Response: apitypes.Exercise{},
			Summary: "Add an exercise to the catalogue",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/exercises/{id}", Scope: ScopeRead,
			Handler:  controller.GetExercise(o.Exercises),
			Response: apitypes.Exercise{},
			Summary:  "One exercise of the owner",
		},
		{
			Method: http.MethodPatch, Path: "/api/v1/exercises/{id}", Scope: ScopeWrite,
			Handler: controller.PatchExercise(o.Exercises),
			Request: apitypes.ExercisePatch{}, Response: apitypes.Exercise{},
			Summary: "Rename, change the defaults of, archive or unarchive an exercise",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/exercises/{id}/prefill", Scope: ScopeRead,
			Handler:  controller.GetPrefill(o.Workouts),
			Response: apitypes.Prefill{},
			Summary:  "The next sets of an exercise to fill in: its target, a repeat after a long gap, or its defaults",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/workouts", Scope: ScopeRead,
			Handler:  controller.ListWorkouts(o.Workouts),
			Response: apitypes.WorkoutList{},
			Summary:  "A page of the history, newest first, filtered by exercise and local dates",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/workouts/active", Scope: ScopeRead,
			Handler:  controller.ActiveWorkout(o.Workouts),
			Response: apitypes.ActiveWorkout{},
			Summary:  "The newest unfinished workout started in the last 12 hours, or null",
		},
		{
			Method: http.MethodPut, Path: "/api/v1/workouts/{id}", Scope: ScopeWrite, Status: http.StatusCreated,
			Handler: controller.PutWorkout(o.Workouts),
			Request: apitypes.WorkoutPut{}, Response: apitypes.Workout{},
			Summary: "Create a workout under the client's id (201), or repeat or replace it (200)",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/workouts/{id}", Scope: ScopeRead,
			Handler:  controller.GetWorkout(o.Workouts),
			Response: apitypes.Workout{},
			Summary:  "One workout with its exercises in position order",
		},
		{
			Method: http.MethodPatch, Path: "/api/v1/workouts/{id}", Scope: ScopeWrite,
			Handler: controller.PatchWorkout(o.Workouts),
			Request: apitypes.WorkoutPatch{}, Response: apitypes.Workout{},
			Summary: "Finish a workout or change its start, notes or bodyweight; a field left out keeps its value",
		},
		{
			Method: http.MethodDelete, Path: "/api/v1/workouts/{id}", Scope: ScopeWrite, Status: http.StatusNoContent,
			Handler: controller.DeleteWorkout(o.Workouts),
			Summary: "Delete a workout with its exercises and sets",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/workouts/{id}/summary", Scope: ScopeRead,
			Handler:  controller.WorkoutSummary(o.Analytics),
			Response: apitypes.WorkoutSummaryReport{},
			Summary:  "Each exercise of a workout against its session before: value, change, previous best and new best",
		},
		{
			Method: http.MethodPut, Path: "/api/v1/workout-exercises/{id}", Scope: ScopeWrite, Status: http.StatusCreated,
			Handler: controller.PutWorkoutExercise(o.Workouts),
			Request: apitypes.WorkoutExercisePut{}, Response: apitypes.WorkoutExercise{},
			Summary: "Add an exercise to a workout under the client's id (201), or repeat or replace it (200)",
		},
		{
			Method: http.MethodDelete, Path: "/api/v1/workout-exercises/{id}", Scope: ScopeWrite, Status: http.StatusNoContent,
			Handler: controller.DeleteWorkoutExercise(o.Workouts),
			Summary: "Remove an exercise added to a workout by mistake, with its sets",
		},
		{
			Method: http.MethodPut, Path: "/api/v1/sets/{id}", Scope: ScopeWrite, Status: http.StatusCreated,
			Handler: controller.PutSet(o.Workouts),
			Request: apitypes.SetPut{}, Response: apitypes.SetEntry{},
			Summary: "Log a set under the client's id (201), or repeat or correct it (200)",
		},
		{
			Method: http.MethodDelete, Path: "/api/v1/sets/{id}", Scope: ScopeWrite, Status: http.StatusNoContent,
			Handler: controller.DeleteSet(o.Workouts),
			Summary: "Remove a logged set",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/analytics/dashboard", Scope: ScopeRead,
			Handler:  controller.Dashboard(o.Analytics),
			Response: apitypes.Dashboard{},
			Summary:  "The next session, insight cards, days since, consistency and weekly workouts as of an instant",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/analytics/exercises/{id}", Scope: ScopeRead,
			Handler:  controller.ExerciseAnalytics(o.Analytics),
			Response: apitypes.ExerciseAnalytics{},
			Summary:  "One exercise's sessions, records, trend, plateau, gaps, weekly volume and next target as of an instant",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/suggestions/next", Scope: ScopeRead,
			Handler:  controller.Suggestion(o.Analytics),
			Response: apitypes.NextSuggestion{},
			Summary:  "The exercise to train next and its target as of an instant, or null while nothing is trained",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/export/sets.csv", Scope: ScopeRead,
			Handler: controller.ExportSetsCSV(o.Exports),
			Summary: "Download every set as CSV, one line per set in workout order",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/export/full.json", Scope: ScopeRead,
			Handler:  controller.ExportFullJSON(o.Exports),
			Response: apitypes.FullExport{},
			Summary:  "Download the profile, exercises, workouts and sets as stored, as one JSON file",
		},
		{
			Method: http.MethodGet, Path: "/api/v1/backup", Scope: ScopeAdmin,
			Handler: controller.Backup(o.Backups),
			Summary: "Download a verified VACUUM INTO copy of the whole database",
		},
	}
}
