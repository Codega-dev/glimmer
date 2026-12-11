package inputs

import (
	"testing"
)

func TestSlider_TrackVariantDefaultsNormal(t *testing.T) {
	s := NewSlider("s")
	if s.Track != SliderTrackNormal {
		t.Errorf("default Track must be SliderTrackNormal, got %v", s.Track)
	}
}

func TestSlider_TrackVariantInvertedAssignment(t *testing.T) {
	s := NewSlider("s")
	s.Track = SliderTrackInverted
	if s.Track != SliderTrackInverted {
		t.Errorf("Track did not retain SliderTrackInverted")
	}
}

func TestSlider_TrackVariantFalseAssignment(t *testing.T) {
	s := NewSlider("s")
	s.Track = SliderTrackFalse
	if s.Track != SliderTrackFalse {
		t.Errorf("Track did not retain SliderTrackFalse")
	}
}
