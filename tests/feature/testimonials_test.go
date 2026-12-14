package feature

import (
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/prijesh1/LaravelGoDemo/bootstrap"
	"github.com/prijesh1/LaravelGoDemo/models"
)

func TestTestimonialsAPI(t *testing.T) {
	t.Setenv("APP_URL", "http://example.com")
	t.Setenv("TESTIMONIALS_PUBLIC_URL", "https://cdn.example.com")

	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)

	client.Get("/").AssertOK()

	client.PostJSON("/api/admin/testimonials", map[string]any{
		"content": "missing name",
	}).AssertStatus(http.StatusUnprocessableEntity)

	created := client.PostJSON("/api/admin/testimonials", map[string]any{
		"name":        "Ananya",
		"designation": "Buyer",
		"content":     "Excellent range",
		"image_url":   "https://cdn.example.com/quotes/a.jpg",
		"avatar_url":  "avatars/a.jpg",
		"sort_order":  2,
	}).AssertOK().JSON[models.Testimonial]()

	if created.TestimonialType != "image" || created.ID == 0 {
		t.Fatalf("created = %+v", created)
	}
	if created.ImageURL == nil || *created.ImageURL != "https://cdn.example.com/quotes/a.jpg" {
		t.Fatalf("image url = %v", created.ImageURL)
	}
	if created.AvatarURL == nil || *created.AvatarURL != "https://cdn.example.com/avatars/a.jpg" {
		t.Fatalf("avatar url = %v", created.AvatarURL)
	}
	client.AssertDatabaseHas("testimonials", db.Values{
		"id":               created.ID,
		"image_url":        "quotes/a.jpg",
		"avatar_url":       "avatars/a.jpg",
		"testimonial_type": "image",
		"is_active":        true,
	})

	active := client.GetJSON("/api/testimonials").AssertOK().JSON[[]models.Testimonial]()
	if len(active) != 1 || active[0].Name != "Ananya" {
		t.Fatalf("active = %+v", active)
	}
	if len(client.GetJSON("/api/testimonials?type=video").AssertOK().JSON[[]models.Testimonial]()) != 0 {
		t.Fatal("video filter should be empty")
	}

	updated := client.PutJSON("/api/admin/testimonials/"+strconv.FormatInt(created.ID, 10), map[string]any{
		"name":       "Ananya",
		"content":    "Watch the film",
		"video_url":  "https://youtu.be/abc",
		"sort_order": 2,
		"is_active":  true,
	}).AssertOK().JSON[models.Testimonial]()
	if updated.TestimonialType != "video" {
		t.Fatalf("updated type = %s", updated.TestimonialType)
	}

	page := client.GetJSON("/api/admin/testimonials?q=ananya").AssertOK().JSON[struct {
		Data  []models.Testimonial `json:"data"`
		Total int                  `json:"total"`
	}]()
	if page.Total != 1 || len(page.Data) != 1 {
		t.Fatalf("page = %+v", page)
	}

	client.DeleteJSON("/api/admin/testimonials/" + strconv.FormatInt(created.ID, 10)).AssertOK()
	if len(client.GetJSON("/api/testimonials").AssertOK().JSON[[]models.Testimonial]()) != 0 {
		t.Fatal("soft-deleted testimonial is still public")
	}
	client.GetJSON("/api/admin/testimonials/" + strconv.FormatInt(created.ID, 10)).AssertNotFound()

	stored, err := model.Query[models.Testimonial]().WhereEq("id", created.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if stored.DeletedAt == nil {
		t.Fatal("delete removed the row instead of setting deleted_at")
	}
}

func TestTestimonialPages(t *testing.T) {
	t.Setenv("APP_URL", "http://example.com")
	t.Setenv("TESTIMONIALS_PUBLIC_URL", "https://cdn.example.com")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.RefreshDatabase)

	client.Get("/").AssertOK().AssertSee("No testimonials yet")
	client.Get("/testimonials/create").AssertOK().AssertSee("New testimonial")
	client.Post("/testimonials", url.Values{
		"content": {"A quote"},
	}).AssertSee("The name field is required.")

	client.Post("/testimonials", url.Values{
		"name":       {"Priya"},
		"content":    {"Loved it"},
		"image_url":  {"quotes/p.jpg"},
		"sort_order": {"1"},
		"is_active":  {"true"},
	}).AssertSee("Testimonial created.").AssertSee("Priya").AssertSee("image")

	item, err := model.Query[models.Testimonial]().WhereEq("name", "Priya").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	id := strconv.FormatInt(item.ID, 10)

	client.Get("/testimonials/" + id + "/edit").AssertOK().AssertSee("Loved it")
	client.Put("/testimonials/"+id, url.Values{
		"name":       {"Priya"},
		"content":    {"Loved it more"},
		"sort_order": {"1"},
		"is_active":  {"false"},
	}).AssertSee("Testimonial updated.").AssertSee("Hidden")

	client.Delete("/testimonials/" + id).AssertSee("Testimonial deleted.").AssertDontSee("Priya")
}
