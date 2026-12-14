package testimonials

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/prijesh1/LaravelGoDemo/models"
	"github.com/prijesh1/LaravelGoDemo/service"
)

type formRequest struct {
	Name        string  `json:"name"`
	Designation *string `json:"designation"`
	Title       *string `json:"title"`
	Content     string  `json:"content"`
	AvatarURL   *string `json:"avatar_url"`
	ImageURL    *string `json:"image_url"`
	VideoURL    *string `json:"video_url"`
	SortOrder   int64   `json:"sort_order"`
	IsActive    bool    `json:"is_active"`
}

func (f *formRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Designation, rule.Max(255)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func (f *formRequest) input() service.Input {
	active := f.IsActive
	return service.Input{
		Name:        f.Name,
		Designation: deref(f.Designation),
		Title:       deref(f.Title),
		Content:     f.Content,
		AvatarURL:   deref(f.AvatarURL),
		ImageURL:    deref(f.ImageURL),
		VideoURL:    deref(f.VideoURL),
		SortOrder:   f.SortOrder,
		IsActive:    &active,
	}
}

type indexPage struct {
	Items []models.Testimonial
	Query string
	Total int
}

type formPage struct {
	Item    models.Testimonial
	Editing bool
}

// Page lists testimonials for the browser.
func Page(r *web.Request) *web.Response {
	query := adminQuery{Page: 1, PerPage: 50}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	page, err := service.New(publicBaseURL()).Paginate(r, service.AdminListOptions{
		Q:       query.Q,
		Page:    query.Page,
		PerPage: query.PerPage,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.View("testimonials.index", indexPage{
		Items: page.Data,
		Query: query.Q,
		Total: page.Total,
	})
}

// Create shows an empty form.
func Create(r *web.Request) *web.Response {
	return web.View("testimonials.form", formPage{
		Item: models.Testimonial{IsActive: true},
	})
}

// Save stores a testimonial from the form and returns to the list.
func Save(r *web.Request) *web.Response {
	form, err := r.Validate[formRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := service.New(publicBaseURL()).Create(r, form.input()); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/testimonials").With("status", "Testimonial created.")
}

// Edit shows the form for one testimonial.
func Edit(r *web.Request) *web.Response {
	item, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.View("testimonials.form", formPage{Item: item, Editing: true})
}

// Change updates a testimonial from the form.
func Change(r *web.Request) *web.Response {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[formRequest]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := service.New(publicBaseURL()).Update(r, id, form.input()); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/testimonials").With("status", "Testimonial updated.")
}

// Remove soft-deletes a testimonial from the list.
func Remove(r *web.Request) *web.Response {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return web.Fail(err)
	}
	if err := service.New(publicBaseURL()).Delete(r, id); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/testimonials").With("status", "Testimonial deleted.")
}

func find(r *web.Request) (models.Testimonial, error) {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return models.Testimonial{}, err
	}
	return service.New(publicBaseURL()).Get(r, id)
}
