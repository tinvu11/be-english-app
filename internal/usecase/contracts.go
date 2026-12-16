// Package usecase implements application business logic. Each logic group in own file.
package usecase

import (
	"context"

	"github.com/evrone/go-clean-template/internal/entity"
)

//go:generate mockgen -source=contracts.go -destination=./mocks_usecase_test.go -package=usecase_test

type (
	Dashboard interface {
		GetDashboard(ctx context.Context, days int) (entity.Dashboard, error)
	}

	// User -.
	User interface {
		Authenticate(ctx context.Context, identity entity.AuthIdentity) (entity.User, error)
		Register(ctx context.Context, username, email, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (string, error)
		GetUser(ctx context.Context, userID string) (entity.User, error)
		UpdateLanguages(ctx context.Context, userID string, nativeLanguageID, targetLanguageID int) (entity.User, error)
		ListWatchHistory(ctx context.Context, userID string, limit, offset int) (entity.UserVideoList, error)
		GetWatchHistory(ctx context.Context, userID string, videoID int64) (entity.UserVideo, bool, error)
		GetVideoState(ctx context.Context, userID string, videoID int64) (entity.VideoState, error)
		ListWatchLater(ctx context.Context, userID string, limit, offset int) (entity.UserVideoList, error)
		UpsertWatchHistory(ctx context.Context, userID string, videoID int64, lastPositionSeconds int) error
		RemoveWatchHistory(ctx context.Context, userID string, videoID int64) error
		SaveWatchLater(ctx context.Context, userID string, videoID int64) error
		RemoveWatchLater(ctx context.Context, userID string, videoID int64) error
		CompleteDictation(ctx context.Context, userID string, videoID, captionID int64) (entity.DictationProgress, error)
		ListCompletedDictations(ctx context.Context, userID string, videoID int64) (entity.DictationProgressList, error)
	}

	// Language manages the platform language catalog.
	Language interface {
		ListLanguages(ctx context.Context) ([]entity.Language, error)
		CreateLanguage(ctx context.Context, code, name, flagEmoji string, isLearnable bool) (entity.Language, error)
		UpdateLanguage(ctx context.Context, id int, name, flagEmoji string, isActive, isLearnable bool) (entity.Language, error)
	}

	// Level manages language-specific proficiency levels and translations.
	Level interface {
		ListLevels(ctx context.Context, languageID *int) ([]entity.Level, error)
		CreateLevel(ctx context.Context, level entity.Level) (entity.Level, error)
		UpdateLevel(ctx context.Context, id int, level entity.Level) (entity.Level, error)
		DeleteLevel(ctx context.Context, id int) error
	}

	// Topic manages topics and their localized names.
	Topic interface {
		ListTopics(ctx context.Context) ([]entity.Topic, error)
		CreateTopic(ctx context.Context, topic entity.Topic) (entity.Topic, error)
		UpdateTopic(ctx context.Context, id int, topic entity.Topic) (entity.Topic, error)
		SetTopicActive(ctx context.Context, id int, isActive bool) (entity.Topic, error)
		DeleteTopic(ctx context.Context, id int) error
	}

	// Channel manages the YouTube channel catalog.
	Channel interface {
		ListChannels(ctx context.Context) ([]entity.Channel, error)
		CreateChannel(ctx context.Context, channel entity.Channel) (entity.Channel, error)
		UpdateChannel(ctx context.Context, id int, channel entity.Channel) (entity.Channel, error)
		DeleteChannel(ctx context.Context, id int) error
	}

	// AdminUser manages application users from the administrator console.
	AdminUser interface {
		ListUsers(ctx context.Context, filter entity.UserFilter) (entity.UserList, error)
		SetUserActive(ctx context.Context, actorID, userID string, isActive bool) (entity.User, error)
		SetUserRole(ctx context.Context, actorID, userID, role string) (entity.User, error)
	}

	// Video manages videos and their related catalog data.
	Video interface {
		ListVideos(ctx context.Context, filter entity.VideoFilter) (entity.VideoList, error)
		GetVideo(ctx context.Context, id int64) (entity.Video, error)
		PreviewYouTubeVideo(ctx context.Context, youtubeURLOrID string) (entity.YouTubeVideoPreview, error)
		AddUserYouTubeVideo(ctx context.Context, userID, youtubeURLOrID string) (entity.Video, bool, error)
		ListUserVideos(ctx context.Context, userID string, limit, offset int) (entity.VideoList, error)
		RemoveUserVideo(ctx context.Context, userID string, videoID int64) error
		CreateVideo(ctx context.Context, input entity.VideoInput) (entity.Video, error)
		UpdateVideo(ctx context.Context, id int64, input entity.VideoInput) (entity.Video, error)
		TransitionVideoStatus(ctx context.Context, id int64, status string) (entity.Video, error)
		DeleteVideo(ctx context.Context, id int64) error
	}

	// Caption manages source captions, pronunciation guides and translations.
	Caption interface {
		ListCaptions(ctx context.Context, videoID int64, filter entity.CaptionFilter) (entity.CaptionList, error)
		ExportSRT(ctx context.Context, videoID int64, languageID int) (string, error)
		CreateCaption(ctx context.Context, videoID int64, input entity.CaptionInput) (entity.Caption, error)
		ImportSRT(ctx context.Context, videoID int64, original []byte, translations []entity.SRTTranslationFile) ([]entity.Caption, error)
		ImportFromYouTube(ctx context.Context, videoID int64, languageCode, mode string) (entity.YouTubeCaptionImportResult, error)
		ImportFromAudio(ctx context.Context, videoID int64, audio []byte, filename, languageCode, mode string) (entity.YouTubeCaptionImportResult, error)
		GetOriginalCaptions(ctx context.Context, videoID int64) (entity.VideoCaptions, error)
		GetTranslatedCaptions(ctx context.Context, userID string, videoID int64) (entity.VideoCaptions, error)
		TranslateCaptions(ctx context.Context, videoID int64, targetLanguageID int, mode string) (entity.CaptionTranslationResult, error)
		UpdateCaption(ctx context.Context, videoID, captionID int64, input entity.CaptionInput) (entity.Caption, error)
		DeleteCaption(ctx context.Context, videoID, captionID int64) error
	}

	Vocabulary interface {
		TranslateWord(ctx context.Context, userID, word string) (entity.VocabularyLookupResult, error)
		GetOverview(ctx context.Context, userID string) (entity.VocabularyOverview, error)
		CreateSet(ctx context.Context, userID, title, colorHex string) (entity.VocabularySet, error)
		ListSets(ctx context.Context, userID string) ([]entity.VocabularySet, error)
		UpdateSet(ctx context.Context, userID string, id int64, title, colorHex string) (entity.VocabularySet, error)
		DeleteSet(ctx context.Context, userID string, id int64) error
		CreateUserVocabulary(ctx context.Context, userID string, input entity.UserVocabularyInput) (entity.UserVocabulary, error)
		ListUserVocabularies(ctx context.Context, userID string, filter entity.UserVocabularyFilter) ([]entity.UserVocabulary, error)
		ListUnlearnedVocabularies(ctx context.Context, userID string, filter entity.UnlearnedVocabularyFilter) ([]entity.UserVocabulary, error)
		UpdateUserVocabulary(ctx context.Context, userID string, id int64, input entity.UserVocabularyUpdate) (entity.UserVocabulary, error)
		DeleteUserVocabulary(ctx context.Context, userID string, id int64) error
	}

	LearningContent interface {
		GetForUser(ctx context.Context, userID string, videoID int64) (entity.VideoLearningContent, error)
	}

	Shadowing interface {
		Assess(ctx context.Context, userID string, videoID, captionID int64, audio []byte, contentType, locale string) (entity.ShadowingAttempt, error)
		ListAttempts(ctx context.Context, userID string, videoID, captionID int64) (entity.ShadowingAttemptList, error)
	}

	Quota interface {
		Consume(ctx context.Context, userID string, feature entity.FeatureKey) (entity.QuotaStatus, error)
	}

	IAP interface {
		VerifyPurchase(ctx context.Context, userID string, input entity.VerifyPurchaseInput) (entity.IAPStatus, error)
		GetStatus(ctx context.Context, userID string) (entity.IAPStatus, error)
		HandleGoogleWebhook(ctx context.Context, body []byte) error
	}
)
