package service_test

import (
	"gamegos_heyal/internal/domain/enum"
	"gamegos_heyal/internal/domain/service"
	"testing"
)

var testcases = []struct {
	name     string
	enumInts int8
	expected string
}{
	{"Grup 0", enum.UndefinedCategory, "Belirtilmemiş Grup"},
	{"Bronz Grup", enum.CategoryBronze, "Bronze"},
	{"Silver Grup", enum.CategorySilver, "Silver"},
	{"Altın Grup", enum.CategoryGold, "Gold"},
}

func TestMapCategoryNameUndefined(t *testing.T) {

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			got := service.MapCategoryName(tc.enumInts)

			if got != tc.expected {
				t.Errorf("expected %s, got %s", tc.expected, got)
			}
		})
	}

}
