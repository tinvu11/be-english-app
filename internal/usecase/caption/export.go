package caption

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/evrone/go-clean-template/internal/entity"
)

// ExportSRT exports the original track when languageID is zero.
func (uc *UseCase) ExportSRT(ctx context.Context, videoID int64, languageID int) (string, error) {
	if videoID <= 0 || languageID < 0 {
		return "", entity.ErrInvalidCaption
	}
	list, err := uc.repo.ListCaptions(ctx, videoID, entity.CaptionFilter{Limit: math.MaxInt})
	if err != nil {
		return "", err
	}

	var srt strings.Builder
	lineEndings := strings.NewReplacer("\r\n", "\n", "\r", "\n")
	cueNumber := 0
	for _, item := range list.Items {
		text := captionTrackText(item, languageID)
		if strings.TrimSpace(text) == "" {
			continue
		}
		cueNumber++
		fmt.Fprintf(&srt, "%d\r\n%s --> %s\r\n", cueNumber, srtTimestamp(item.StartTimeMS), srtTimestamp(item.EndTimeMS))
		for line := range strings.SplitSeq(lineEndings.Replace(text), "\n") {
			// A blank line terminates a cue in SRT.
			if strings.TrimSpace(line) != "" {
				srt.WriteString(line)
				srt.WriteString("\r\n")
			}
		}
		srt.WriteString("\r\n")
	}
	if cueNumber == 0 {
		return "", entity.ErrCaptionTrackNotFound
	}
	return srt.String(), nil
}

func captionTrackText(item entity.Caption, languageID int) string {
	if languageID == 0 {
		return item.Content
	}
	for _, translation := range item.Translations {
		if translation.LanguageID == languageID {
			return translation.Text
		}
	}
	return ""
}

func srtTimestamp(ms int64) string {
	return fmt.Sprintf("%02d:%02d:%02d,%03d", ms/3_600_000, ms/60_000%60, ms/1000%60, ms%1000)
}
