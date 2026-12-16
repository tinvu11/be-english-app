package usecase_test

import (
	"math"
	"testing"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/usecase/caption"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestExportSRTUsesStoredCaptions(t *testing.T) {
	t.Parallel()
	repository := NewMockCaptionRepo(gomock.NewController(t))
	const videoID int64 = 10
	const vietnameseID = 2
	const frenchID = 3
	list := entity.CaptionList{Total: 3, Items: []entity.Caption{
		{SentenceOrder: 7, StartTimeMS: 0, EndTimeMS: 1500, Content: "Hello\r\n\r\nworld",
			Translations: []entity.CaptionTranslation{{LanguageID: frenchID, Text: "Bonjour"}}},
		{SentenceOrder: 10, StartTimeMS: 4180, EndTimeMS: 5399, Content: "Good morning",
			Translations: []entity.CaptionTranslation{{LanguageID: vietnameseID, Text: "Chào\nbuổi sáng"}}},
		{SentenceOrder: 15, StartTimeMS: 3_723_004, EndTimeMS: 3_724_005, Content: "Goodbye",
			Translations: []entity.CaptionTranslation{{LanguageID: vietnameseID, Text: "Tạm biệt"}}},
	}}
	repository.EXPECT().ListCaptions(gomock.Any(), videoID, entity.CaptionFilter{Limit: math.MaxInt}).Return(list, nil).Times(3)
	uc := caption.New(repository, nil, nil, nil, nil, nil, nil, 0)

	original, err := uc.ExportSRT(t.Context(), videoID, 0)
	require.NoError(t, err)
	assert.Equal(t, "1\r\n00:00:00,000 --> 00:00:01,500\r\nHello\r\nworld\r\n\r\n"+
		"2\r\n00:00:04,180 --> 00:00:05,399\r\nGood morning\r\n\r\n"+
		"3\r\n01:02:03,004 --> 01:02:04,005\r\nGoodbye\r\n\r\n", original)

	translated, err := uc.ExportSRT(t.Context(), videoID, vietnameseID)
	require.NoError(t, err)
	assert.Equal(t, "1\r\n00:00:04,180 --> 00:00:05,399\r\nChào\r\nbuổi sáng\r\n\r\n"+
		"2\r\n01:02:03,004 --> 01:02:04,005\r\nTạm biệt\r\n\r\n", translated)

	_, err = uc.ExportSRT(t.Context(), videoID, 99)
	require.ErrorIs(t, err, entity.ErrCaptionTrackNotFound)
}
