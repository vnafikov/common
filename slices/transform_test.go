package slices_test

import (
	"testing"

	"github.com/vnafikov/common/slices"
)

func TestTransform(t *testing.T) {
	t.Parallel()

	type originalData struct {
		name  string
		value int
	}

	type transformedData struct {
		title  string
		value  int
		number float64
	}

	t.Run("Transform", func(t *testing.T) {
		t.Parallel()
		t.Log("Transform")

		originalDataList := []originalData{
			{name: "Lorem", value: 1},
			{name: "ipsum", value: 15},
			{name: "dolor", value: -2},
		}
		expectedDataList := []transformedData{
			{title: "Lorem-transformed", value: 1, number: 10},
			{title: "ipsum-transformed", value: 15, number: 150},
			{title: "dolor-transformed", value: -2, number: -20},
		}
		transformedDataList := slices.Transform(originalDataList, func(entity *originalData) transformedData {
			return transformedData{
				title:  entity.name + "-transformed",
				value:  entity.value,
				number: float64(entity.value * 10),
			}
		})
		for i := range expectedDataList {
			if transformedDataList[i] != expectedDataList[i] {
				t.Errorf("got %+v; want %+v", transformedDataList[i], expectedDataList[i])
			}
		}
	})
}

func TestTransformPtr(t *testing.T) {
	t.Parallel()

	type originalData struct {
		name  string
		value int
	}

	type transformedData struct {
		title  string
		value  int
		number float64
	}

	t.Run("TransformPtr", func(t *testing.T) {
		t.Parallel()
		t.Log("TransformPtr")

		originalDataList := []*originalData{
			{name: "Lorem", value: 1},
			{name: "ipsum", value: 15},
			{name: "dolor", value: -2},
		}
		expectedDataList := []transformedData{
			{title: "Lorem-transformed", value: 1, number: 10},
			{title: "ipsum-transformed", value: 15, number: 150},
			{title: "dolor-transformed", value: -2, number: -20},
		}
		transformedDataList := slices.TransformPtr(originalDataList, func(entity *originalData) transformedData {
			return transformedData{
				title:  entity.name + "-transformed",
				value:  entity.value,
				number: float64(entity.value * 10),
			}
		})
		for i := range expectedDataList {
			if transformedDataList[i] != expectedDataList[i] {
				t.Errorf("got %+v; want %+v", transformedDataList[i], expectedDataList[i])
			}
		}
	})
}
