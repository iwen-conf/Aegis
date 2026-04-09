package app

import (
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/retriever"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
)

func TestBuildSpecialistReviewerDefaultsToRulebased(t *testing.T) {
	store := retriever.NewLibrary()
	reviewer, err := buildSpecialistReviewer(context.Background(), Config{}, observability.NewLogger(), store, &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("buildSpecialistReviewer returned error: %v", err)
	}
	if reviewer == nil {
		t.Fatal("expected reviewer")
	}
}

func TestBuildSpecialistReviewerBuildsMixedReviewerWhenExternalProfilesExist(t *testing.T) {
	store := retriever.NewLibrary()
	reviewer, err := buildSpecialistReviewer(context.Background(), Config{
		LLMProvider: "openai_compatible",
	}, observability.NewLogger(), store, &stubPromptSettingsReader{})
	if err != nil {
		t.Fatalf("buildSpecialistReviewer returned error: %v", err)
	}
	if reviewer == nil {
		t.Fatal("expected reviewer")
	}
}
