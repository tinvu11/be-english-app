package caption

import (
	"context"

	"github.com/evrone/go-clean-template/internal/entity"
	"github.com/evrone/go-clean-template/internal/usecase"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type tracedUseCase struct{ next usecase.Caption }

func newTraced(next usecase.Caption) usecase.Caption { return &tracedUseCase{next: next} }

func (u *tracedUseCase) ListCaptions(ctx context.Context, videoID int64, filter entity.CaptionFilter) (entity.CaptionList, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.ListCaptions")
	items, err := u.next.ListCaptions(ctx, videoID, filter)
	finishSpan(span, err)
	return items, err
}
func (u *tracedUseCase) ExportSRT(ctx context.Context, videoID int64, languageID int) (string, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.ExportSRT")
	data, err := u.next.ExportSRT(ctx, videoID, languageID)
	finishSpan(span, err)
	return data, err
}
func (u *tracedUseCase) CreateCaption(ctx context.Context, videoID int64, input entity.CaptionInput) (entity.Caption, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.CreateCaption")
	item, err := u.next.CreateCaption(ctx, videoID, input)
	finishSpan(span, err)
	return item, err
}
func (u *tracedUseCase) ImportSRT(ctx context.Context, videoID int64, original []byte, translations []entity.SRTTranslationFile) ([]entity.Caption, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.ImportSRT")
	items, err := u.next.ImportSRT(ctx, videoID, original, translations)
	finishSpan(span, err)
	return items, err
}
func (u *tracedUseCase) ImportFromYouTube(ctx context.Context, videoID int64, languageCode, mode string) (entity.YouTubeCaptionImportResult, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.ImportFromYouTube")
	item, err := u.next.ImportFromYouTube(ctx, videoID, languageCode, mode)
	finishSpan(span, err)
	return item, err
}
func (u *tracedUseCase) ImportFromAudio(ctx context.Context, videoID int64, audio []byte, filename, languageCode, mode string) (entity.YouTubeCaptionImportResult, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.ImportFromAudio")
	item, err := u.next.ImportFromAudio(ctx, videoID, audio, filename, languageCode, mode)
	finishSpan(span, err)
	return item, err
}
func (u *tracedUseCase) GetOriginalCaptions(ctx context.Context, videoID int64) (entity.VideoCaptions, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.GetOriginalCaptions")
	items, err := u.next.GetOriginalCaptions(ctx, videoID)
	finishSpan(span, err)
	return items, err
}
func (u *tracedUseCase) GetTranslatedCaptions(ctx context.Context, userID string, videoID int64) (entity.VideoCaptions, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.GetTranslatedCaptions")
	items, err := u.next.GetTranslatedCaptions(ctx, userID, videoID)
	finishSpan(span, err)
	return items, err
}
func (u *tracedUseCase) TranslateCaptions(ctx context.Context, videoID int64, targetLanguageID int, mode string) (entity.CaptionTranslationResult, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.TranslateCaptions")
	item, err := u.next.TranslateCaptions(ctx, videoID, targetLanguageID, mode)
	finishSpan(span, err)
	return item, err
}
func (u *tracedUseCase) UpdateCaption(ctx context.Context, videoID, captionID int64, input entity.CaptionInput) (entity.Caption, error) {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.UpdateCaption")
	item, err := u.next.UpdateCaption(ctx, videoID, captionID, input)
	finishSpan(span, err)
	return item, err
}
func (u *tracedUseCase) DeleteCaption(ctx context.Context, videoID, captionID int64) error {
	ctx, span := otel.Tracer("usecase.caption").Start(ctx, "CaptionUseCase.DeleteCaption")
	err := u.next.DeleteCaption(ctx, videoID, captionID)
	finishSpan(span, err)
	return err
}

func finishSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}
