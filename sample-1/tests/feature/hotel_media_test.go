package feature_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestHotelMediaUploadValidationAndRBAC(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("public"))
	client.Seed("rbac")

	admin := createUserWithRole(t, client, models.RoleAdmin)
	hotelierA := createUserWithRole(t, client, models.RoleHotelier)
	hotelierB := createUserWithRole(t, client, models.RoleHotelier)

	hotel := client.ActingAs(&hotelierA).PostJSON("/hotels", map[string]any{
		"name":    "Media Test Resort",
		"address": "10 Coast Blvd",
		"city":    "Goa",
		"country": "India",
		"phone":   "+91 98200 10003",
		"email":   "mediatest@example.com",
	}).AssertCreated().JSON[struct {
		Hotel models.Hotel `json:"hotel"`
	}]().Hotel

	featuredURL := "/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/media/featured"
	galleryURL := "/hotels/" + strconv.FormatInt(hotel.ID, 10) + "/media/gallery"

	// Non-image file is rejected with 422.
	client.ActingAs(&hotelierA).WithHeader("Accept", "application/json").
		Upload(featuredURL, nil, webtest.FakeFile("image", "evil.txt", 10)).
		AssertUnprocessable().AssertInvalid("image")

	// Admin cannot upload media (403); Hotelier B gets 404.
	client.ActingAs(&admin).WithHeader("Accept", "application/json").
		Upload(featuredURL, nil, webtest.FakeImage("image", "photo.png", 16, 16)).
		AssertForbidden()

	client.ActingAs(&hotelierB).WithHeader("Accept", "application/json").
		Upload(featuredURL, nil, webtest.FakeImage("image", "photo.png", 16, 16)).
		AssertNotFound()

	// Owning hotelier uploads featured image and 2 gallery images, reorders, and removes one.
	res := client.ActingAs(&hotelierA).WithHeader("Accept", "application/json").
		Upload(featuredURL, nil, webtest.FakeImage("image", "hero.png", 32, 32)).
		AssertOK()

	uploaded := res.JSON[struct {
		FeaturedImageURL string `json:"featured_image_url"`
	}]()
	if !strings.HasPrefix(uploaded.FeaturedImageURL, "/storage/hotels/featured/") {
		t.Fatalf("unexpected featured_image_url: %q", uploaded.FeaturedImageURL)
	}

	img1 := client.ActingAs(&hotelierA).WithHeader("Accept", "application/json").
		Upload(galleryURL, nil, webtest.FakeImage("image", "g1.png", 32, 32)).
		AssertCreated().JSON[struct {
		Image models.HotelImage `json:"image"`
	}]().Image

	img2 := client.ActingAs(&hotelierA).WithHeader("Accept", "application/json").
		Upload(galleryURL, nil, webtest.FakeImage("image", "g2.png", 32, 32)).
		AssertCreated().JSON[struct {
		Image models.HotelImage `json:"image"`
	}]().Image

	client.ActingAs(&hotelierA).PutJSON(galleryURL+"/order", map[string]any{
		"image_ids": []int64{img2.ID, img1.ID},
	}).AssertOK().AssertJSONPath("images.0.id", img2.ID)

	client.ActingAs(&hotelierA).DeleteJSON(galleryURL + "/" + strconv.FormatInt(img1.ID, 10)).AssertNoContent()

	// Owning hotelier can remove the featured image; another hotelier gets 404.
	client.ActingAs(&hotelierB).DeleteJSON(featuredURL).AssertNotFound()
	client.ActingAs(&hotelierA).DeleteJSON(featuredURL).AssertNoContent()
}

