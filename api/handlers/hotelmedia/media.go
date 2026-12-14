package hotelmedia

import (
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/audit"
	"app/models"
	"app/policies"
	"app/services"
)

type UploadImageForm struct {
	Image *web.Upload `json:"image"`
}

func (f *UploadImageForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Image, rule.Required, rule.Mimes("jpg", "jpeg", "png", "webp"), rule.Max(5120)))
}

type ReorderGalleryForm struct {
	ImageIDs []int64 `json:"image_ids"`
}

func (f *ReorderGalleryForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ImageIDs, rule.Required))
}

func loadAuthHotel(r *web.Request) (*models.Hotel, *web.Response) {
	id, err := strconv.ParseInt(r.PathValue("hotel"), 10, 64)
	if err != nil || id <= 0 {
		return nil, web.Abort(404)
	}
	h, err := services.From(r).Hotels.FindHotel(r, id)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return nil, web.Abort(404)
		}
		return nil, web.Fail(err)
	}
	if err := auth.Authorize(r, policies.UpdateHotel(h)); err != nil {
		return nil, web.Fail(err)
	}
	return h, nil
}

func UploadFeatured(r *web.Request) *web.Response {
	hotel, fail := loadAuthHotel(r)
	if fail != nil {
		return fail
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
	if err := services.From(r).Hotels.SetFeaturedImage(r, hotel, &url); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.featured_uploaded", Summary: "Uploaded featured cover image for \"" + hotel.Name + "\"",
		NewValues: map[string]any{"featured_image_url": url},
	})
	if wantsJSON(r) {
		return web.JSON(map[string]any{"featured_image_url": url, "hotel": hotel})
	}
	inertia.Flash(r, "success", "Featured image uploaded.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func DestroyFeatured(r *web.Request) *web.Response {
	hotel, fail := loadAuthHotel(r)
	if fail != nil {
		return fail
	}
	oldURL := hotel.FeaturedImageURL
	if err := services.From(r).Hotels.SetFeaturedImage(r, hotel, nil); err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.featured_removed", Summary: "Removed featured cover image for \"" + hotel.Name + "\"",
		OldValues: map[string]any{"featured_image_url": oldURL}, NewValues: map[string]any{"featured_image_url": nil},
	})
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Featured image removed.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func StoreGallery(r *web.Request) *web.Response {
	hotel, fail := loadAuthHotel(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[UploadImageForm]()
	if err != nil {
		return web.Fail(err)
	}
	path, err := form.Image.Store(r, storage.Use("public"), "hotels/gallery")
	if err != nil {
		return web.Fail(err)
	}
	img, err := services.From(r).Hotels.AddGalleryImage(r, hotel, "/storage/"+path)
	if err != nil {
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(img.ID),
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
	hotel, fail := loadAuthHotel(r)
	if fail != nil {
		return fail
	}
	form, err := r.Validate[ReorderGalleryForm]()
	if err != nil {
		return web.Fail(err)
	}
	images, err := services.From(r).Hotels.ReorderGallery(r, hotel, form.ImageIDs)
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
	hotel, fail := loadAuthHotel(r)
	if fail != nil {
		return fail
	}
	imgID, err := strconv.ParseInt(r.PathValue("image"), 10, 64)
	if err != nil || imgID <= 0 {
		return web.Abort(404)
	}
	deletedURL, err := services.From(r).Hotels.DeleteGalleryImage(r, hotel, imgID)
	if err != nil {
		if errors.Is(err, services.ErrNotFound) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	audit.Record(r, audit.Entry{
		HotelID: audit.Int64Ptr(hotel.ID), HotelName: audit.StrPtr(hotel.Name), EntityType: "hotel", EntityID: audit.Int64Ptr(hotel.ID),
		Action: "media.gallery_deleted", Summary: "Removed gallery photo from \"" + hotel.Name + "\"",
		OldValues: map[string]any{"image_url": deletedURL},
	})
	if wantsJSON(r) {
		return web.NoContent()
	}
	inertia.Flash(r, "success", "Gallery image removed.")
	return web.Redirect("/hotels/" + strconv.FormatInt(hotel.ID, 10))
}

func wantsJSON(r *web.Request) bool { return r.WantsJSON() && r.Header.Get("X-Inertia") == "" }
