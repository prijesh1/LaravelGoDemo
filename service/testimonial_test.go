package service

import (
	"testing"

	"github.com/prijesh1/LaravelGoDemo/models"
)

func TestMapFromInputDerivesType(t *testing.T) {
	active := true
	in := Input{
		Name:        " Ananya ",
		Designation: " Buyer ",
		Content:     " Excellent ",
		ImageURL:    "https://cdn.example.com/quotes/a.jpg",
		SortOrder:   2,
		IsActive:    &active,
	}

	item := mapFromInput("https://cdn.example.com", in, &models.Testimonial{}, true)
	if item.Name != "Ananya" || item.TestimonialType != TypeImage {
		t.Fatalf("mapped %+v", item)
	}
	if item.ImageURL == nil || *item.ImageURL != "quotes/a.jpg" {
		t.Fatalf("image key = %v", item.ImageURL)
	}
	if item.MediaURL == nil || *item.MediaURL != "quotes/a.jpg" {
		t.Fatalf("media key = %v", item.MediaURL)
	}

	in.VideoURL = "https://youtu.be/abc"
	item = mapFromInput("https://cdn.example.com", in, &models.Testimonial{}, true)
	if item.TestimonialType != TypeVideo || item.VideoURL == nil || *item.VideoURL != "https://youtu.be/abc" {
		t.Fatalf("video mapped %+v", item)
	}
}

func TestActiveFlag(t *testing.T) {
	on := true
	off := false
	if !activeFlag(nil, true) {
		t.Fatal("create without is_active should be active")
	}
	if activeFlag(nil, false) {
		t.Fatal("update without is_active should be inactive")
	}
	if !activeFlag(&on, false) || activeFlag(&off, true) {
		t.Fatal("explicit bool should win")
	}
}

func TestPickByIDs(t *testing.T) {
	items := []models.Testimonial{{ID: 2, Name: "b"}, {ID: 9, Name: "i"}, {ID: 4, Name: "d"}}
	got := pickByIDs(items, []int64{4, 4, 9, 1})
	if len(got) != 2 || got[0].ID != 4 || got[1].ID != 9 {
		t.Fatalf("got %+v", got)
	}
}

func TestNormalizePage(t *testing.T) {
	page, perPage := normalizePage(0, 0)
	if page != 1 || perPage != 15 {
		t.Fatalf("defaults = %d %d", page, perPage)
	}
	page, perPage = normalizePage(3, 500)
	if page != 3 || perPage != 100 {
		t.Fatalf("capped = %d %d", page, perPage)
	}
}
