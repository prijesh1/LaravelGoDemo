package testimonials

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"testimonials/service"
)

type upsertRequest struct {
	Name        string  `json:"name"`
	Designation *string `json:"designation"`
	Title       *string `json:"title"`
	Content     string  `json:"content"`
	AvatarURL   *string `json:"avatar_url"`
	ImageURL    *string `json:"image_url"`
	VideoURL    *string `json:"video_url"`
	SortOrder   int64   `json:"sort_order"`
	IsActive    *bool   `json:"is_active"`
}

func (f *upsertRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Designation, rule.Max(255)),
		rule.Field(&f.Title, rule.Max(255)),
		rule.Field(&f.Content, rule.Required),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func (f *upsertRequest) input() service.Input {
	return service.Input{
		Name:        f.Name,
		Designation: deref(f.Designation),
		Title:       deref(f.Title),
		Content:     f.Content,
		AvatarURL:   deref(f.AvatarURL),
		ImageURL:    deref(f.ImageURL),
		VideoURL:    deref(f.VideoURL),
		SortOrder:   f.SortOrder,
		IsActive:    f.IsActive,
	}
}

type activeQuery struct {
	Type  string  `json:"type"`
	IDs   []int64 `json:"ids"`
	Limit int     `json:"limit"`
}

func (f *activeQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.In("text", "image", "video")),
		rule.Field(&f.Limit, rule.Min(0)),
	)
}

type adminQuery struct {
	Q       string `json:"q"`
	Page    int    `json:"page"`
	PerPage int    `json:"per_page"`
}

func (f *adminQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Page, rule.Min(1)),
		rule.Field(&f.PerPage, rule.Min(1), rule.Max(100)),
	)
}

// Active answers GET /api/testimonials.
func (t *Testimonials) Active(r *web.Request) *web.Response {
	query := activeQuery{}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	items, err := t.svc.ListActive(r, service.ActiveListOptions{
		Type:  query.Type,
		IDs:   query.IDs,
		Limit: query.Limit,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(items)
}

// Index answers GET /api/admin/testimonials.
func (t *Testimonials) Index(r *web.Request) *web.Response {
	query := adminQuery{Page: 1, PerPage: 15}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}
	page, err := t.svc.Paginate(r, service.AdminListOptions{
		Q:       query.Q,
		Page:    query.Page,
		PerPage: query.PerPage,
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page)
}

// Show answers GET /api/admin/testimonials/{testimonial}.
func (t *Testimonials) Show(r *web.Request) *web.Response {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return web.Fail(err)
	}
	item, err := t.svc.Get(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(item)
}

// Store answers POST /api/admin/testimonials.
func (t *Testimonials) Store(r *web.Request) *web.Response {
	form, err := r.Validate[upsertRequest]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := t.svc.Create(r, form.input())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(item)
}

// Update answers PUT and POST /api/admin/testimonials/{testimonial}.
func (t *Testimonials) Update(r *web.Request) *web.Response {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[upsertRequest]()
	if err != nil {
		return web.Fail(err)
	}
	item, err := t.svc.Update(r, id, form.input())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(item)
}

// Destroy answers DELETE /api/admin/testimonials/{testimonial}.
func (t *Testimonials) Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("testimonial")
	if err != nil {
		return web.Fail(err)
	}
	if err := t.svc.Delete(r, id); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"message": "Testimonial deleted successfully"})
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
