package translation

import "context"

type Translator interface {
	Translate(
		ctx context.Context,
		text string,
		sourceLang string,
		targetLang string,
	) (string, error)
}
