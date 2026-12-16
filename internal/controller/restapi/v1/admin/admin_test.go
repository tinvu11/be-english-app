package admin

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errInvalidAdminToken = errors.New("invalid token")

type verifierStub struct{}

func (verifierStub) Verify(_ context.Context, token string) (entity.AuthIdentity, error) {
	if token != "valid-admin-token" {
		return entity.AuthIdentity{}, errInvalidAdminToken
	}

	return entity.AuthIdentity{UID: "firebase-admin", Email: "admin@example.com"}, nil
}

type usersStub struct {
	role string
}

func (stub usersStub) Authenticate(_ context.Context, identity entity.AuthIdentity) (entity.User, error) {
	return entity.User{
		ID:          "6fc48ba8-b5ca-46d9-87f1-d5e51f063763",
		FirebaseUID: identity.UID,
		Email:       identity.Email,
		Username:    "admin",
		Role:        stub.role,
		IsActive:    true,
	}, nil
}

func (stub usersStub) GetUser(ctx context.Context, _ string) (entity.User, error) {
	return stub.Authenticate(ctx, entity.AuthIdentity{UID: "firebase-admin", Email: "admin@example.com"})
}

func (stub usersStub) UpdateLanguages(context.Context, string, int, int) (entity.User, error) {
	return entity.User{}, nil
}

func (stub usersStub) ListWatchHistory(context.Context, string, int, int) (entity.UserVideoList, error) {
	return entity.UserVideoList{}, nil
}
func (stub usersStub) GetWatchHistory(context.Context, string, int64) (entity.UserVideo, bool, error) {
	return entity.UserVideo{}, false, nil
}
func (stub usersStub) GetVideoState(context.Context, string, int64) (entity.VideoState, error) {
	return entity.VideoState{}, nil
}

func (stub usersStub) ListWatchLater(context.Context, string, int, int) (entity.UserVideoList, error) {
	return entity.UserVideoList{}, nil
}

func (stub usersStub) UpsertWatchHistory(context.Context, string, int64, int) error { return nil }
func (stub usersStub) RemoveWatchHistory(context.Context, string, int64) error      { return nil }

func (stub usersStub) CompleteDictation(context.Context, string, int64, int64) (entity.DictationProgress, error) {
	return entity.DictationProgress{}, nil
}
func (stub usersStub) ListCompletedDictations(context.Context, string, int64) (entity.DictationProgressList, error) {
	return entity.DictationProgressList{}, nil
}
func (stub usersStub) SaveWatchLater(context.Context, string, int64) error   { return nil }
func (stub usersStub) RemoveWatchLater(context.Context, string, int64) error { return nil }

func (usersStub) Register(context.Context, string, string, string) (entity.User, error) {
	return entity.User{}, entity.ErrLocalAuthDisabled
}

func (usersStub) Login(context.Context, string, string) (string, error) {
	return "", entity.ErrLocalAuthDisabled
}

type loggerStub struct{}

func (loggerStub) Debug(any, ...any)   {}
func (loggerStub) Info(string, ...any) {}
func (loggerStub) Warn(string, ...any) {}
func (loggerStub) Error(any, ...any)   {}
func (loggerStub) Fatal(any, ...any)   {}

type languagesStub struct{}

func (languagesStub) ListLanguages(context.Context) ([]entity.Language, error) {
	return []entity.Language{{ID: 1, Code: "en", Name: "English", FlagEmoji: "🇬🇧", IsActive: true}}, nil
}

func (languagesStub) CreateLanguage(_ context.Context, code, name, flagEmoji string, isLearnable bool) (entity.Language, error) {
	return entity.Language{ID: 1, Code: code, Name: name, FlagEmoji: flagEmoji, IsLearnable: isLearnable, IsActive: true}, nil
}

func (languagesStub) UpdateLanguage(_ context.Context, id int, name, flagEmoji string, isActive, isLearnable bool) (entity.Language, error) {
	return entity.Language{ID: id, Code: "en", Name: name, FlagEmoji: flagEmoji, IsActive: isActive, IsLearnable: isLearnable}, nil
}

type levelsStub struct{}

func (levelsStub) ListLevels(context.Context, *int) ([]entity.Level, error) {
	return []entity.Level{{ID: 1, Code: "A1", LanguageID: 1}}, nil
}

func (levelsStub) CreateLevel(_ context.Context, level entity.Level) (entity.Level, error) {
	level.ID = 1

	return level, nil
}

func (levelsStub) UpdateLevel(_ context.Context, id int, level entity.Level) (entity.Level, error) {
	level.ID = id

	return level, nil
}

func (levelsStub) DeleteLevel(context.Context, int) error { return nil }

type topicsStub struct{}

func (topicsStub) ListTopics(context.Context) ([]entity.Topic, error) { return []entity.Topic{}, nil }
func (topicsStub) CreateTopic(_ context.Context, topic entity.Topic) (entity.Topic, error) {
	topic.ID = 1
	return topic, nil
}
func (topicsStub) UpdateTopic(_ context.Context, id int, topic entity.Topic) (entity.Topic, error) {
	topic.ID = id
	return topic, nil
}
func (topicsStub) SetTopicActive(_ context.Context, id int, active bool) (entity.Topic, error) {
	return entity.Topic{ID: id, IsActive: active}, nil
}
func (topicsStub) DeleteTopic(context.Context, int) error { return nil }

type channelsStub struct{}

func (channelsStub) ListChannels(context.Context) ([]entity.Channel, error) {
	return []entity.Channel{}, nil
}
func (channelsStub) CreateChannel(_ context.Context, channel entity.Channel) (entity.Channel, error) {
	channel.ID = 1
	return channel, nil
}
func (channelsStub) UpdateChannel(_ context.Context, id int, channel entity.Channel) (entity.Channel, error) {
	channel.ID = id
	return channel, nil
}
func (channelsStub) DeleteChannel(context.Context, int) error { return nil }

type adminUsersStub struct{}

func (adminUsersStub) ListUsers(_ context.Context, filter entity.UserFilter) (entity.UserList, error) {
	if filter.Role != "" && filter.Role != entity.RoleUser && filter.Role != entity.RoleAdmin {
		return entity.UserList{}, entity.ErrInvalidUserFilter
	}
	return entity.UserList{Items: []entity.AdminUser{}, Total: 0}, nil
}

func (adminUsersStub) SetUserActive(_ context.Context, _, userID string, active bool) (entity.User, error) {
	return entity.User{ID: userID, IsActive: active, Role: entity.RoleUser}, nil
}

func (adminUsersStub) SetUserRole(_ context.Context, _, userID, role string) (entity.User, error) {
	return entity.User{ID: userID, IsActive: true, Role: role}, nil
}

type videosStub struct{}

func (videosStub) ListVideos(context.Context, entity.VideoFilter) (entity.VideoList, error) {
	return entity.VideoList{Items: []entity.Video{}, Total: 0}, nil
}
func (videosStub) GetVideo(_ context.Context, id int64) (entity.Video, error) {
	return entity.Video{ID: id, Status: entity.VideoStatusDraft, Topics: []entity.VideoTopic{}}, nil
}
func (videosStub) PreviewYouTubeVideo(context.Context, string) (entity.YouTubeVideoPreview, error) {
	return entity.YouTubeVideoPreview{YouTubeID: "dQw4w9WgXcQ", Title: "Preview"}, nil
}
func (videosStub) AddUserYouTubeVideo(context.Context, string, string) (entity.Video, bool, error) {
	return entity.Video{}, false, nil
}
func (videosStub) ListUserVideos(context.Context, string, int, int) (entity.VideoList, error) {
	return entity.VideoList{}, nil
}
func (videosStub) RemoveUserVideo(context.Context, string, int64) error { return nil }
func (videosStub) CreateVideo(_ context.Context, input entity.VideoInput) (entity.Video, error) {
	return entity.Video{ID: 1, Title: input.Title, YouTubeID: input.YouTubeID, Status: input.Status}, nil
}
func (videosStub) UpdateVideo(_ context.Context, id int64, input entity.VideoInput) (entity.Video, error) {
	return entity.Video{ID: id, Title: input.Title, YouTubeID: input.YouTubeID, Status: input.Status}, nil
}
func (videosStub) TransitionVideoStatus(_ context.Context, id int64, status string) (entity.Video, error) {
	return entity.Video{ID: id, Status: status}, nil
}
func (videosStub) DeleteVideo(context.Context, int64) error { return nil }

type captionsStub struct{}

func (captionsStub) ListCaptions(context.Context, int64, entity.CaptionFilter) (entity.CaptionList, error) {
	return entity.CaptionList{Items: []entity.Caption{}}, nil
}
func (captionsStub) ExportSRT(_ context.Context, videoID int64, languageID int) (string, error) {
	if videoID != 10 {
		return "", entity.ErrVideoNotFound
	}
	switch languageID {
	case 0:
		return "1\r\n00:00:00,000 --> 00:00:01,500\r\nHello\r\n\r\n", nil
	case 2:
		return "1\r\n00:00:00,000 --> 00:00:01,500\r\nXin chào\r\n\r\n", nil
	default:
		return "", entity.ErrCaptionTrackNotFound
	}
}
func (captionsStub) CreateCaption(_ context.Context, videoID int64, input entity.CaptionInput) (entity.Caption, error) {
	return entity.Caption{ID: 1, VideoID: videoID, SentenceOrder: input.SentenceOrder, Content: input.Content}, nil
}
func (captionsStub) ImportSRT(context.Context, int64, []byte, []entity.SRTTranslationFile) ([]entity.Caption, error) {
	return []entity.Caption{}, nil
}
func (captionsStub) ImportFromYouTube(context.Context, int64, string, string) (entity.YouTubeCaptionImportResult, error) {
	return entity.YouTubeCaptionImportResult{}, nil
}
func (captionsStub) ImportFromAudio(context.Context, int64, []byte, string, string, string) (entity.YouTubeCaptionImportResult, error) {
	return entity.YouTubeCaptionImportResult{}, nil
}
func (captionsStub) GetOriginalCaptions(context.Context, int64) (entity.VideoCaptions, error) {
	return entity.VideoCaptions{}, nil
}
func (captionsStub) GetTranslatedCaptions(context.Context, string, int64) (entity.VideoCaptions, error) {
	return entity.VideoCaptions{}, nil
}
func (captionsStub) TranslateCaptions(context.Context, int64, int, string) (entity.CaptionTranslationResult, error) {
	return entity.CaptionTranslationResult{}, nil
}
func (captionsStub) UpdateCaption(_ context.Context, videoID, captionID int64, input entity.CaptionInput) (entity.Caption, error) {
	return entity.Caption{ID: captionID, VideoID: videoID, SentenceOrder: input.SentenceOrder, Content: input.Content}, nil
}
func (captionsStub) DeleteCaption(context.Context, int64, int64) error { return nil }

func adminTestApp(role string) *fiber.App {
	app := fiber.New()
	NewRoutes(app.Group("/v1"), usersStub{role: role}, languagesStub{}, levelsStub{}, topicsStub{}, channelsStub{}, adminUsersStub{}, videosStub{}, captionsStub{}, verifierStub{}, loggerStub{}, dashboardStub{})

	return app
}

func TestVideoErrorReportsSafeYouTubeAPIReason(t *testing.T) {
	app := fiber.New()
	ctrl := &controller{log: loggerStub{}}
	app.Get("/preview", func(ctx *fiber.Ctx) error {
		return ctrl.videoError(ctx, &entity.YouTubeProviderStatusError{
			StatusCode: http.StatusForbidden, Reason: "quotaExceeded",
		})
	})

	response := performAdminRequest(t, app, http.MethodGet, "/preview", "", nil)
	defer response.Body.Close()
	require.Equal(t, http.StatusBadGateway, response.StatusCode)
	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	assert.Contains(t, string(body), "YouTube Data API status 403 (quotaExceeded)")
}

func performAdminRequest(t *testing.T, app *fiber.App, method, path, token string, body []byte) *http.Response {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := app.Test(req)
	require.NoError(t, err)

	return resp
}

func TestExportCaptionsSRT(t *testing.T) {
	const route = "/v1/admin/videos/10/captions/export"
	app := adminTestApp(entity.RoleAdmin)
	for _, tt := range []struct {
		name, query, filename, text string
	}{
		{name: "original", filename: "video-10-original.srt", text: "Hello"},
		{name: "translation", query: "?languageId=2", filename: "video-10-translation-2.srt", text: "Xin chào"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response := performAdminRequest(t, app, http.MethodGet, route+tt.query, "valid-admin-token", nil)
			defer response.Body.Close()
			require.Equal(t, http.StatusOK, response.StatusCode)
			assert.Equal(t, "application/x-subrip; charset=utf-8", response.Header.Get("Content-Type"))
			assert.Equal(t, `attachment; filename="`+tt.filename+`"`, response.Header.Get("Content-Disposition"))
			body, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			assert.Equal(t, "1\r\n00:00:00,000 --> 00:00:01,500\r\n"+tt.text+"\r\n\r\n", string(body))
		})
	}
	for _, tt := range []struct {
		name, path, token string
		app               *fiber.App
		status            int
	}{
		{"no token", route, "", app, http.StatusUnauthorized},
		{"non admin", route, "valid-admin-token", adminTestApp(entity.RoleUser), http.StatusForbidden},
		{"invalid language", route + "?languageId=0", "valid-admin-token", app, http.StatusBadRequest},
		{"empty language", route + "?languageId=", "valid-admin-token", app, http.StatusBadRequest},
		{"missing translation", route + "?languageId=3", "valid-admin-token", app, http.StatusNotFound},
		{"missing video", "/v1/admin/videos/11/captions/export", "valid-admin-token", app, http.StatusNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			response := performAdminRequest(t, tt.app, http.MethodGet, tt.path, tt.token, nil)
			defer response.Body.Close()
			assert.Equal(t, tt.status, response.StatusCode)
			assert.Empty(t, response.Header.Get("Content-Disposition"))
		})
	}
}

func TestCreateVideoRequiresUploadedAudio(t *testing.T) {
	app := adminTestApp(entity.RoleAdmin)
	metadata := `{"title":"Example","youtubeId":"dQw4w9WgXcQ","durationSeconds":30,"status":"draft","languageId":1,"levelId":1,"channelId":1}`

	for _, withAudio := range []bool{false, true} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		require.NoError(t, writer.WriteField("video", metadata))
		if withAudio {
			file, err := writer.CreateFormFile("audio", "example.mp3")
			require.NoError(t, err)
			_, err = file.Write([]byte("audio data"))
			require.NoError(t, err)
		}
		require.NoError(t, writer.Close())
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/admin/videos", &body)
		request.Header.Set("Authorization", "Bearer valid-admin-token")
		request.Header.Set("Content-Type", writer.FormDataContentType())
		response, err := app.Test(request)
		require.NoError(t, err)
		response.Body.Close()
		if withAudio {
			assert.Equal(t, http.StatusCreated, response.StatusCode)
		} else {
			assert.Equal(t, http.StatusBadRequest, response.StatusCode)
		}
	}
}

func TestAdminLogin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		role   string
		body   string
		status int
	}{
		{name: "admin", role: entity.RoleAdmin, body: `{"idToken":"valid-admin-token"}`, status: http.StatusOK},
		{name: "non admin", role: entity.RoleUser, body: `{"idToken":"valid-admin-token"}`, status: http.StatusForbidden},
		{name: "invalid token", role: entity.RoleAdmin, body: `{"idToken":"invalid"}`, status: http.StatusUnauthorized},
		{name: "missing token", role: entity.RoleAdmin, body: `{}`, status: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resp := performAdminRequest(t, adminTestApp(test.role), http.MethodPost, "/v1/admin/auth/login", "", []byte(test.body))
			defer resp.Body.Close()

			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}

func TestAdminMe(t *testing.T) {
	t.Parallel()

	t.Run("admin", func(t *testing.T) {
		t.Parallel()

		resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), http.MethodGet, "/v1/admin/me", "valid-admin-token", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Contains(t, string(body), `"role":"admin"`)
	})

	t.Run("non admin", func(t *testing.T) {
		t.Parallel()

		resp := performAdminRequest(t, adminTestApp(entity.RoleUser), http.MethodGet, "/v1/admin/me", "valid-admin-token", nil)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	})
}

func TestAdminLanguages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "list", method: http.MethodGet, path: "/v1/admin/languages", status: http.StatusOK},
		{name: "create", method: http.MethodPost, path: "/v1/admin/languages", body: `{"code":"vi","name":"Vietnamese","flagEmoji":"🇻🇳"}`, status: http.StatusCreated},
		{name: "update", method: http.MethodPut, path: "/v1/admin/languages/1", body: `{"name":"English","flagEmoji":"🇬🇧","isActive":false,"isLearnable":true}`, status: http.StatusOK},
		{name: "invalid id", method: http.MethodPut, path: "/v1/admin/languages/invalid", body: `{"name":"English","flagEmoji":"🇬🇧","isActive":true}`, status: http.StatusBadRequest},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), test.method, test.path, "valid-admin-token", []byte(test.body))
			defer resp.Body.Close()

			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}

func TestAdminLevels(t *testing.T) {
	t.Parallel()

	validBody := `{"code":"A1","languageId":1,"translations":[{"languageId":1,"name":"Beginner"}]}`
	tests := []struct {
		name   string
		method string
		path   string
		body   string
		status int
	}{
		{name: "list", method: http.MethodGet, path: "/v1/admin/levels?language_id=1", status: http.StatusOK},
		{name: "invalid filter", method: http.MethodGet, path: "/v1/admin/levels?language_id=x", status: http.StatusBadRequest},
		{name: "create", method: http.MethodPost, path: "/v1/admin/levels", body: validBody, status: http.StatusCreated},
		{name: "create without translations", method: http.MethodPost, path: "/v1/admin/levels", body: `{"code":"A2","languageId":1}`, status: http.StatusCreated},
		{name: "update", method: http.MethodPut, path: "/v1/admin/levels/1", body: validBody, status: http.StatusOK},
		{name: "update with empty translations", method: http.MethodPut, path: "/v1/admin/levels/1", body: `{"code":"A2","languageId":1,"translations":[]}`, status: http.StatusOK},
		{name: "delete", method: http.MethodDelete, path: "/v1/admin/levels/1", status: http.StatusNoContent},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), test.method, test.path, "valid-admin-token", []byte(test.body))
			defer resp.Body.Close()

			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}

func TestAdminTopics(t *testing.T) {
	t.Parallel()
	valid := `{"slug":"travel","iconUrl":"https://example.com/icon.svg","isActive":true,"translations":[{"languageId":1,"name":"Travel"}]}`
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{name: "list", method: http.MethodGet, path: "/v1/admin/topics", status: http.StatusOK},
		{name: "create", method: http.MethodPost, path: "/v1/admin/topics", body: valid, status: http.StatusCreated},
		{name: "update", method: http.MethodPut, path: "/v1/admin/topics/1", body: valid, status: http.StatusOK},
		{name: "disable", method: http.MethodPatch, path: "/v1/admin/topics/1/status", body: `{"isActive":false}`, status: http.StatusOK},
		{name: "delete", method: http.MethodDelete, path: "/v1/admin/topics/1", status: http.StatusNoContent},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), test.method, test.path, "valid-admin-token", []byte(test.body))
			defer resp.Body.Close()
			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}

func TestAdminChannels(t *testing.T) {
	t.Parallel()
	valid := `{"channelYoutubeId":"UC123","channelName":"Channel","avatarUrl":"https://example.com/avatar.jpg","isActive":true}`
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{name: "list", method: http.MethodGet, path: "/v1/admin/channels", status: http.StatusOK},
		{name: "create", method: http.MethodPost, path: "/v1/admin/channels", body: valid, status: http.StatusCreated},
		{name: "update", method: http.MethodPut, path: "/v1/admin/channels/1", body: valid, status: http.StatusOK},
		{name: "delete", method: http.MethodDelete, path: "/v1/admin/channels/1", status: http.StatusNoContent},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), test.method, test.path, "valid-admin-token", []byte(test.body))
			defer resp.Body.Close()
			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}

func TestAdminUsers(t *testing.T) {
	t.Parallel()
	targetID := "5f5cb6d2-0043-4b85-a085-8b94efc14ac3"
	tests := []struct {
		name, method, path, body string
		status                   int
	}{
		{name: "list", method: http.MethodGet, path: "/v1/admin/users?search=test&role=user&is_active=true&limit=20&offset=0", status: http.StatusOK},
		{name: "invalid filter", method: http.MethodGet, path: "/v1/admin/users?role=owner", status: http.StatusBadRequest},
		{name: "premium filter", method: http.MethodGet, path: "/v1/admin/users?is_premium=true", status: http.StatusOK},
		{name: "invalid premium filter", method: http.MethodGet, path: "/v1/admin/users?is_premium=unknown", status: http.StatusBadRequest},
		{name: "lock", method: http.MethodPatch, path: "/v1/admin/users/" + targetID + "/status", body: `{"isActive":false}`, status: http.StatusOK},
		{name: "promote", method: http.MethodPatch, path: "/v1/admin/users/" + targetID + "/role", body: `{"role":"admin"}`, status: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			resp := performAdminRequest(t, adminTestApp(entity.RoleAdmin), test.method, test.path, "valid-admin-token", []byte(test.body))
			defer resp.Body.Close()
			assert.Equal(t, test.status, resp.StatusCode)
		})
	}
}
