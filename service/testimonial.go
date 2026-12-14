// Package service is the testimonial use cases from the Goravel package:
// create, update, soft delete, admin listing, and the storefront list.
package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/model"

	"github.com/prijesh1/LaravelGoDemo/models"
)

const (
	TypeText  = "text"
	TypeImage = "image"
	TypeVideo = "video"
)

// ActiveListOptions is the storefront filter.
// Type is text, image, or video. IDs keeps that order. Limit 0 means no cap.
type ActiveListOptions struct {
	Type  string
	IDs   []int64
	Limit int
}

// AdminListOptions is the admin table filter. Page is 1-based.
type AdminListOptions struct {
	Q       string
	Page    int
	PerPage int
}

// Page is one admin page. It replaces the Goravel datatable payload.
type Page struct {
	Data    []models.Testimonial `json:"data"`
	Total   int                  `json:"total"`
	Page    int                  `json:"page"`
	PerPage int                  `json:"per_page"`
}

// Input is a create or update body after validation.
// IsActive nil means active on create, and inactive on update. The Goravel
// form did the same: a missing checkbox was active on create and off on update.
type Input struct {
	Name        string
	Designation string
	Title       string
	Content     string
	AvatarURL   string
	ImageURL    string
	VideoURL    string
	SortOrder   int64
	IsActive    *bool
}

// Service reads and writes testimonials. PublicBaseURL prefixes stored media keys.
type Service struct {
	PublicBaseURL string
}

// New returns a service. publicBaseURL may be empty; stored keys are then returned as stored.
func New(publicBaseURL string) Service {
	return Service{PublicBaseURL: strings.TrimRight(strings.TrimSpace(publicBaseURL), "/")}
}

// Get returns one testimonial that has not been soft-deleted.
func (s Service) Get(ctx context.Context, id int64) (models.Testimonial, error) {
	item, err := s.visible().WhereEq("id", id).Sole(ctx)
	if err != nil {
		return models.Testimonial{}, err
	}
	s.resolve(&item)
	return item, nil
}

// Create inserts a testimonial. The type is chosen from the media fields.
func (s Service) Create(ctx context.Context, in Input) (models.Testimonial, error) {
	item := mapFromInput(s.PublicBaseURL, in, &models.Testimonial{}, true)
	if err := model.Create(ctx, item); err != nil {
		return models.Testimonial{}, err
	}
	s.resolve(item)
	return *item, nil
}

// Update replaces the editable columns of one testimonial.
func (s Service) Update(ctx context.Context, id int64, in Input) (models.Testimonial, error) {
	item, err := s.visible().WhereEq("id", id).Sole(ctx)
	if err != nil {
		return models.Testimonial{}, err
	}
	mapFromInput(s.PublicBaseURL, in, &item, false)
	if err := model.Save(ctx, &item); err != nil {
		return models.Testimonial{}, err
	}
	s.resolve(&item)
	return item, nil
}

// Delete soft-deletes one testimonial by setting deleted_at.
func (s Service) Delete(ctx context.Context, id int64) error {
	item, err := s.visible().WhereEq("id", id).Sole(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	item.DeletedAt = &now
	return model.Save(ctx, &item)
}

// ListActive returns published testimonials in sort order, for a storefront.
func (s Service) ListActive(ctx context.Context, opts ActiveListOptions) ([]models.Testimonial, error) {
	query := s.visible().WhereEq("is_active", true)
	if typ := normalizeType(opts.Type); typ != "" {
		query = query.WhereEq("testimonial_type", typ)
	}

	var (
		items []models.Testimonial
		err   error
	)
	if len(opts.IDs) > 0 {
		items, err = query.WhereIn("id", opts.IDs).Get(ctx)
		if err != nil {
			return nil, err
		}
		items = pickByIDs(items, opts.IDs)
		if opts.Limit > 0 && opts.Limit < len(items) {
			items = items[:opts.Limit]
		}
	} else {
		query = query.OrderBy("sort_order").OrderBy("id")
		if opts.Limit > 0 {
			query = query.Limit(opts.Limit)
		}
		items, err = query.Get(ctx)
		if err != nil {
			return nil, err
		}
	}

	s.resolveAll(items)
	return items, nil
}

// ListByIDs returns those ids, active or not, in the order of ids.
// Unknown and soft-deleted ids are dropped. The Goravel admin theme picker used this.
func (s Service) ListByIDs(ctx context.Context, ids []int64) ([]models.Testimonial, error) {
	if len(ids) == 0 {
		return []models.Testimonial{}, nil
	}
	items, err := s.visible().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	items = pickByIDs(items, ids)
	s.resolveAll(items)
	return items, nil
}

// Paginate is the admin list. Inactive rows are included. Soft-deleted rows are not.
func (s Service) Paginate(ctx context.Context, opts AdminListOptions) (Page, error) {
	page, perPage := normalizePage(opts.Page, opts.PerPage)
	search := strings.TrimSpace(opts.Q)

	total, err := s.adminQuery(search).Count(ctx)
	if err != nil {
		return Page{}, err
	}
	items, err := s.adminQuery(search).OrderBy("sort_order").OrderBy("id").ForPage(page, perPage).Get(ctx)
	if err != nil {
		return Page{}, err
	}
	s.resolveAll(items)
	return Page{Data: items, Total: total, Page: page, PerPage: perPage}, nil
}

func (s Service) visible() *model.Builder[models.Testimonial] {
	return model.Query[models.Testimonial]().WhereNull("deleted_at")
}

func (s Service) adminQuery(search string) *model.Builder[models.Testimonial] {
	query := s.visible()
	if search == "" {
		return query
	}
	pattern := "%" + search + "%"
	return query.WhereGroup(func(q *model.Builder[models.Testimonial]) *model.Builder[models.Testimonial] {
		q = q.WhereLike("name", pattern, false).
			OrWhereLike("designation", pattern, false).
			OrWhereLike("title", pattern, false).
			OrWhereLike("content", pattern, false)
		if id, err := strconv.ParseInt(search, 10, 64); err == nil {
			q = q.OrWhereEq("id", id)
		}
		return q
	})
}

func (s Service) resolve(item *models.Testimonial) {
	if item == nil {
		return
	}
	batch := []models.Testimonial{*item}
	s.resolveAll(batch)
	*item = batch[0]
}

func (s Service) resolveAll(items []models.Testimonial) {
	for i := range items {
		items[i].AvatarURL = publicPointer(s.PublicBaseURL, items[i].AvatarURL)
		items[i].ImageURL = publicPointer(s.PublicBaseURL, items[i].ImageURL)
		items[i].MediaURL = publicPointer(s.PublicBaseURL, items[i].MediaURL)
	}
}

func publicPointer(base string, value *string) *string {
	if value == nil {
		return nil
	}
	resolved := PublicURL(base, *value)
	if resolved == "" {
		return nil
	}
	return &resolved
}

func mapFromInput(base string, in Input, item *models.Testimonial, creating bool) *models.Testimonial {
	avatar := StoredPath(base, in.AvatarURL)
	image := StoredPath(base, in.ImageURL)
	video := strings.TrimSpace(in.VideoURL)

	testimonialType := TypeText
	media := ""
	if video != "" {
		testimonialType = TypeVideo
		media = video
	} else if image != "" {
		testimonialType = TypeImage
		media = image
	}

	item.Name = strings.TrimSpace(in.Name)
	item.Designation = stringPointer(in.Designation)
	item.Title = stringPointer(in.Title)
	item.TestimonialType = testimonialType
	item.Content = stringPointer(in.Content)
	item.MediaURL = stringPointer(media)
	item.AvatarURL = stringPointer(avatar)
	item.ImageURL = stringPointer(image)
	item.VideoURL = stringPointer(video)
	item.IsActive = activeFlag(in.IsActive, creating)
	item.SortOrder = in.SortOrder
	return item
}

func activeFlag(value *bool, creating bool) bool {
	if value != nil {
		return *value
	}
	return creating
}

func normalizeType(value string) string {
	switch strings.TrimSpace(value) {
	case TypeText, TypeImage, TypeVideo:
		return strings.TrimSpace(value)
	default:
		return ""
	}
}

func normalizePage(page, perPage int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 15
	}
	if perPage > 100 {
		perPage = 100
	}
	return page, perPage
}

func stringPointer(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// pickByIDs keeps items whose id is in ids, in the order of ids.
func pickByIDs(items []models.Testimonial, ids []int64) []models.Testimonial {
	byID := make(map[int64]models.Testimonial, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	out := make([]models.Testimonial, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if item, ok := byID[id]; ok && !seen[id] {
			seen[id] = true
			out = append(out, item)
		}
	}
	return out
}
