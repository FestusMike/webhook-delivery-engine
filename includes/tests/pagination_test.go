package tests

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"

	"webhook-delivery-engine/includes"
)

func TestBuildPagination(t *testing.T) {
	for _, test := range []struct {
		name                                            string
		page, size, total, effectiveSize, pages, offset int64
		next, previous                                  bool
	}{
		{"empty", 1, 20, 0, 20, 0, 0, false, false},
		{"empty later page", 4, 10, 0, 10, 0, 30, false, false},
		{"first page", 1, 20, 147, 20, 8, 0, true, false},
		{"last page", 8, 20, 147, 20, 8, 140, false, true},
		{"beyond last page", 4, 10, 25, 10, 3, 30, false, true},
		{"exact division", 2, 20, 40, 20, 2, 20, false, true},
		{"default size", 1, 0, 25, 20, 2, 0, true, false},
		{"maximum size", 2, 500, 150, 100, 2, 100, false, true},
		{"large total", 1, 20, math.MaxInt64, 20, 461168601842738791, 0, true, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			meta, err := includes.BuildPagination(test.page, test.size, test.total)
			if err != nil {
				t.Fatal(err)
			}
			got := meta.Pagination
			if got.Page != test.page || got.PageSize != test.effectiveSize || got.TotalItems != test.total || got.TotalPages != test.pages || got.Offset != test.offset || got.HasNext != test.next || got.HasPrevious != test.previous {
				t.Errorf("unexpected pagination: %+v", got)
			}
		})
	}
	for _, input := range [][3]int64{{0, 20, 0}, {-1, 20, 0}, {1, -1, 0}, {1, 20, -1}, {math.MaxInt64, 20, 0}} {
		if _, err := includes.BuildPagination(input[0], input[1], input[2]); err == nil {
			t.Errorf("accepted invalid inputs: %v", input)
		}
	}
}

func TestWrapperWithPagination(t *testing.T) {
	meta, err := includes.BuildPagination(4, 10, 25)
	if err != nil {
		t.Fatal(err)
	}
	body := includes.APIResponseWrapper{
		Success: true,
		Code:    includes.CodeRetrieved,
		Message: "Retrieved.",
		Data:    []string{},
		Meta:    meta,
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	// Literal JSON catches changed tags and verifies Offset stays out of JSON.
	want := `{"success":true,"code":"RETRIEVED","message":"Retrieved.","data":[],"errors":null,"meta":{"pagination":{"page":4,"page_size":10,"total_pages":3,"total_items":25,"has_next":false,"has_previous":true}}}`
	var gotJSON, wantJSON any
	if err := json.Unmarshal(encoded, &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(want), &wantJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, wantJSON) {
		t.Errorf("got %s, want %s", encoded, want)
	}
}
