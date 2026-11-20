package translator

import (
	"context"
	"errors"
	"testing"
)

func TestGoogleTranslatorTranslate(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		sourceLang string
		targetLang string
		want       string
		wantErr    bool
	}{
		{
			name:       "translates German to Spanish",
			input:      "Guten Morgen",
			sourceLang: "de",
			targetLang: "es",
			want:       "Buenos días",
		},
		{
			name:       "translates a sentence",
			input:      "Das Wetter ist heute schön.",
			sourceLang: "de",
			targetLang: "es",
			want:       "El tiempo está bonito hoy.",
		},
		{
			name:       "handles empty text",
			input:      "",
			sourceLang: "de",
			targetLang: "es",
			want:       "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false

			translator := &GoogleTranslator{
				translate: func(
					ctx context.Context,
					text string,
					targetLang string,
				) (string, error) {
					called = true

					if text != tt.input {
						t.Errorf("input text = %q, want %q", text, tt.input)
					}

					if targetLang != tt.targetLang {
						t.Errorf(
							"target language = %q, want %q",
							targetLang,
							tt.targetLang,
						)
					}

					return tt.want, nil
				},
			}

			got, err := translator.Translate(
				context.Background(),
				tt.input,
				tt.sourceLang,
				tt.targetLang,
			)

			if err != nil {
				t.Fatalf("Translate() unexpected error: %v", err)
			}

			if !called {
				t.Fatal("translation function was not called")
			}

			if got != tt.want {
				t.Errorf("Translate() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGoogleTranslatorTranslateError(t *testing.T) {
	expectedErr := errors.New("translation service unavailable")

	translator := &GoogleTranslator{
		translate: func(
			ctx context.Context,
			text string,
			targetLang string,
		) (string, error) {
			return "", expectedErr
		},
	}

	got, err := translator.Translate(
		context.Background(),
		"Hallo",
		"de",
		"es",
	)

	if !errors.Is(err, expectedErr) {
		t.Errorf("error = %v, want %v", err, expectedErr)
	}

	if got != "" {
		t.Errorf("Translate() = %q, want empty string", got)
	}
}

func TestGoogleTranslatorPassesContext(t *testing.T) {
	type contextKey string

	ctx := context.WithValue(
		context.Background(),
		contextKey("test"),
		"test-value",
	)

	translator := &GoogleTranslator{
		translate: func(
			gotCtx context.Context,
			text string,
			targetLang string,
		) (string, error) {
			if gotCtx.Value(contextKey("test")) != "test-value" {
				t.Error("context was not passed correctly")
			}

			return "Hallo", nil
		},
	}

	_, err := translator.Translate(ctx, "Hello", "en", "de")
	if err != nil {
		t.Fatalf("Translate() unexpected error: %v", err)
	}
}
