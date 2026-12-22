package giu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_popupStateID(t *testing.T) {
	tests := []struct {
		name      string
		openedAs  string
		builtAs   string
		wantEqual bool
	}{
		{name: "same name", openedAs: "Confirm", builtAs: "Confirm", wantEqual: true},
		{name: "different names", openedAs: "Confirm", builtAs: "Info", wantEqual: false},
		{name: "### id opened without title (Msgbox)", openedAs: "###Msgbox", builtAs: "Info###Msgbox", wantEqual: true},
		{name: "### id with different titles", openedAs: "Error###Msgbox", builtAs: "Info###Msgbox", wantEqual: true},
		{name: "last ### wins", openedAs: "###id", builtAs: "a###b###id", wantEqual: true},
		{name: "## stays part of the id", openedAs: "##id", builtAs: "Title##id", wantEqual: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opened, built := popupStateID(tt.openedAs), popupStateID(tt.builtAs)
			if tt.wantEqual {
				assert.Equal(t, opened, built)
			} else {
				assert.NotEqual(t, opened, built)
			}
		})
	}
}
