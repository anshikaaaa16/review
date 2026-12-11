package hotelmedia

import (
	"context"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
)

type UploadImageForm struct {
	Image *web.Upload `json:"image"`
}

func (f *UploadImageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Image, rule.Required, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(5120)),
	)
}

type ReorderGalleryForm struct {
	ImageIDs []int64 `json:"image_ids"`
}

func (f *ReorderGalleryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ImageIDs, rule.Required),
	)
}

func UploadFeatured(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UploadImageForm]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.Use("public"), "hotels/featured")
	if err != nil {
		return web.Fail(err)
	}

	url := "/storage/" + path
	if err := model.Update(r, &hotel, db.Values{"featured_image_url": url}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.featured_uploaded", Summary: "Uploaded featured cover image for \"" + hotel.Name + "\"",
		NewValues: map[string]any{"featured_image_url": url},
	})

	if wantsJSON(r) {
		return web.JSON(map[string]any{
			"featured_image_url": url,
			"hotel":              hotel,
		})
	}

	inertia.Flash(r, "success", "Featured image uploaded.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func DestroyFeatured(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	oldURL := hotel.FeaturedImageURL
	if err := model.Update(r, &hotel, db.Values{"featured_image_url": nil}); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.featured_removed", Summary: "Removed featured cover image for \"" + hotel.Name + "\"",
		OldValues: map[string]any{"featured_image_url": oldURL},
		NewValues: map[string]any{"featured_image_url": nil},
	})

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Featured image removed.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func StoreGallery(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UploadImageForm]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.Image.Store(r, storage.Use("public"), "hotels/gallery")
	if err != nil {
		return web.Fail(err)
	}

	nextOrder, err := db.SelectOne[int](
		r,
		"SELECT COALESCE(MAX(sort_order), -1) + 1 FROM hotel_images WHERE hotel_id = ?",
		hotel.ID,
	)
	if err != nil {
		return web.Fail(err)
	}

	img := models.HotelImage{
		HotelID:   hotel.ID,
		ImageURL:  "/storage/" + path,
		SortOrder: nextOrder,
	}
	if err := model.Create(r, &img); err != nil {
		return web.Fail(err)
	}

	// If the hotel has no featured cover image yet, automatically use this first uploaded gallery photo.
	if hotel.FeaturedImageURL == nil || *hotel.FeaturedImageURL == "" {
		_ = model.Update(r, &hotel, db.Values{"featured_image_url": img.ImageURL})
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "hotel", EntityID: audit.Int64Ptr(img.ID),
		Action: "media.gallery_uploaded", Summary: "Uploaded gallery photo for \"" + hotel.Name + "\"",
		NewValues: map[string]any{"image_url": img.ImageURL},
	})

	if wantsJSON(r) {
		return web.Created(map[string]any{"image": img})
	}

	inertia.Flash(r, "success", "Gallery image added.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func ReorderGallery(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ReorderGalleryForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := db.Transaction(r, func(ctx context.Context) error {
		for idx, id := range form.ImageIDs {
			_, err := db.Exec(
				ctx,
				"UPDATE hotel_images SET sort_order = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND hotel_id = ?",
				idx, id, hotel.ID,
			)
			if err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return web.Fail(err)
	}

	images, err := model.Query[models.HotelImage]().
		WhereEq("hotel_id", hotel.ID).
		OrderBy("sort_order").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	if wantsJSON(r) {
		return web.JSON(map[string]any{"images": images})
	}

	inertia.Flash(r, "success", "Gallery order updated.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func DestroyGallery(r *web.Request) *web.Response {
	hotel, err := model.FromRoute[models.Hotel](r, "hotel")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(&hotel)); err != nil {
		return web.Fail(err)
	}

	img, err := model.Query[models.HotelImage]().
		WhereEq("hotel_id", hotel.ID).
		FromRoute(r, "image")
	if err != nil {
		return web.Fail(err)
	}

	deletedURL := img.ImageURL
	if err := model.Delete(r, &img); err != nil {
		return web.Fail(err)
	}

	if hotel.FeaturedImageURL != nil && *hotel.FeaturedImageURL == deletedURL {
		nextImg, err := model.Query[models.HotelImage]().WhereEq("hotel_id", hotel.ID).OrderBy("sort_order").OrderBy("id").First(r)
		if err == nil {
			_ = model.Update(r, &hotel, db.Values{"featured_image_url": nextImg.ImageURL})
		} else {
			_ = model.Update(r, &hotel, db.Values{"featured_image_url": nil})
		}
	}

	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name),
		EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.gallery_deleted", Summary: "Removed gallery photo from \"" + hotel.Name + "\"",
		OldValues: map[string]any{"image_url": deletedURL},
	})

	if wantsJSON(r) {
		return web.NoContent()
	}

	inertia.Flash(r, "success", "Gallery image removed.")

	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool {
	return r.WantsJSON() && r.Header.Get("X-Inertia") == ""
}
