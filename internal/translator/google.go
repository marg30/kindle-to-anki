package translator

import (
	"context"

	gt "gopkg.gilang.dev/translator/v2"
)

type translateFunc func(
	ctx context.Context,
	text string,
	targetLang string,
) (string, error)

type GoogleTranslator struct {
	translate translateFunc
}

func NewGoogleTranslator() *GoogleTranslator {
	google := gt.NewGoogleTranslator()

	return &GoogleTranslator{
		translate: func(
			ctx context.Context,
			text string,
			targetLang string,
		) (string, error) {
			result, err := gt.TranslateWith(ctx, google, text, targetLang)
			if err != nil {
				return "", err
			}

			return result.Text, nil
		},
	}
}

func (t *GoogleTranslator) Translate(
	ctx context.Context,
	text string,
	sourceLang string,
	targetLang string,
) (string, error) {
	// This Google implementation automatically detects the source language.
	_ = sourceLang

	return t.translate(ctx, text, targetLang)
}
