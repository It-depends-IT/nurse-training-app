package integration

import (
	"backend/integration/harness"
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func pngImage(t *testing.T, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for x := range 4 {
		for y := range 4 {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegImage(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func gifImage(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := gif.Encode(&buf, image.NewPaletted(image.Rect(0, 0, 4, 4), color.Palette{color.Black, color.White}), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// webpImage is the header of a lossy WebP file, which is what type detection looks at.
func webpImage() []byte {
	return append([]byte("RIFF\x1a\x00\x00\x00WEBPVP8 "), make([]byte, 16)...)
}

func uploadAsset(t *testing.T, api harness.API, method, path, companyId, collection, filename, contentType string, data []byte) *harness.Response {
	t.Helper()
	fields := map[string]string{"company_uuid": companyId}
	if collection != "" {
		fields["collection"] = collection
	}
	return api.Upload(method, path, fields, harness.FilePart{Field: "file", Filename: filename, ContentType: contentType, Data: data})
}

func fetch(t *testing.T, env *harness.Env, url string) (int, []byte, http.Header) {
	t.Helper()
	res, err := env.HTTP.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	return res.StatusCode, body, res.Header
}

func TestAssetUploadAndDownload(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	data := pngImage(t, color.RGBA{R: 255, A: 255})
	// The declared type is not trusted: a PNG declared as JPEG is a PNG.
	asset := uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "  logos  ", "../../etc/logo.png", "image/jpeg", data).
		Expect(http.StatusCreated).Object()
	if asset.Str("mimetype") != "image/png" || asset.Num("size") != float64(len(data)) ||
		asset.Str("filename") != "logo.png" || asset.Str("collection") != "logos" || asset.Str("company_uuid") != company.UUID {
		t.Fatalf("unexpected asset: %v", asset)
	}
	id := asset.Str("uuid")

	file := cms.Get("/assets/" + id + "/file").Expect(http.StatusOK)
	if !bytes.Equal(file.Body, data) {
		t.Fatal("the downloaded file differs from the upload")
	}
	for header, want := range map[string]string{
		"Content-Type":            "image/png",
		"Content-Disposition":     `inline; filename=logo.png`,
		"X-Content-Type-Options":  "nosniff",
		"Content-Security-Policy": "default-src 'none'; sandbox",
	} {
		if got := file.Header.Get(header); got != want {
			t.Errorf("%s: expected %q, got %q", header, want, got)
		}
	}

	if got := cms.Get("/assets/" + id).Expect(http.StatusOK).Object(); got.Str("uuid") != id {
		t.Fatalf("unexpected asset: %v", got)
	}
	if harness.Find(cms.Get("/assets").Expect(http.StatusOK).Objects(), "uuid", id) == nil {
		t.Fatal("the asset is listed")
	}

	// Every accepted type, and a default collection and filename.
	for name, upload := range map[string][]byte{"jpeg": jpegImage(t), "gif": gifImage(t), "webp": webpImage()} {
		got := uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "   ", "image/"+name, upload).Expect(http.StatusCreated).Object()
		if got.Str("mimetype") != "image/"+name || got.Str("collection") != "assets" || got.Str("filename") != got.Str("uuid") {
			t.Fatalf("unexpected %s asset: %v", name, got)
		}
	}
}

func TestAssetsHaveALinkInsteadOfTheirPath(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	data := pngImage(t, color.White)
	asset := uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "a.png", "image/png", data).Expect(http.StatusCreated).Object()
	id := asset.Str("uuid")

	// Logos and option images are shown by the frontend, so every asset response has
	// the public link instead of the object key (docs/code_standards.md: "Object keys
	// and asset paths are internal and are never returned to clients").
	option := harness.Create(t, cms, "/options", H{"question_uuid": newContentQuestion(t, cms, company), "is_correct": true, "sort_index": 0, "image_uuid": id})
	harness.Create(t, cms, "/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#000000", "secondary_color": "#ffffff", "logo_asset_uuid": id})
	me := env.Auth(t, admin.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding")

	for name, body := range map[string]harness.Object{
		"POST /assets":                asset,
		"GET /assets/{id}":            cms.Get("/assets/" + id).Expect(http.StatusOK).Object(),
		"GET /assets":                 harness.Find(cms.Get("/assets").Expect(http.StatusOK).Objects(), "uuid", id),
		"GET /options/{id} image":     cms.Get("/options/" + option.Str("uuid")).Expect(http.StatusOK).Object().Obj("image"),
		"GET /company-brandings logo": cms.Get("/company-brandings").Expect(http.StatusOK).Objects()[0].Obj("logo_asset"),
		"GET /api/auth/me logo":       me.Obj("logo_asset"),
	} {
		if body.Has("path") {
			t.Errorf("%s returns the object key: %v", name, body["path"])
		}
		if !strings.HasPrefix(body.Str("url"), env.CDNURL+"/") {
			t.Errorf("%s has no CDN link: %v", name, body)
		}
	}
	if me.Obj("logo_asset").Str("url") != me.Str("logo_url") {
		t.Errorf("the logo's url and logo_url are the same link: %v", me)
	}
	if status, body, _ := fetch(t, env, asset.Str("url")); status != http.StatusOK || !bytes.Equal(body, data) {
		t.Fatalf("the link serves the file without a token, got %d", status)
	}

	// Replacing the file changes the link in the response.
	replaced := uploadAsset(t, cms, http.MethodPut, "/assets/"+id, company.UUID, "", "b.png", "image/png", pngImage(t, color.Black)).Expect(http.StatusOK).Object()
	if replaced.Str("url") == asset.Str("url") || replaced.Has("path") {
		t.Fatalf("a replaced asset has a new link and no path: %v", replaced)
	}
}

// newContentQuestion creates a module, case and question in the company's department.
func newContentQuestion(t *testing.T, cms harness.API, company harness.Company) string {
	t.Helper()
	module := harness.Create(t, cms, "/modules", H{"department_uuid": company.DepartmentUUID, "title": "Images"}).Str("uuid")
	caseId := harness.Create(t, cms, "/cases", H{"module_uuid": module, "type": "CASE", "sort_index": 0}).Str("uuid")
	return harness.Create(t, cms, "/questions", H{"case_uuid": caseId, "type": "IMAGE", "option_sort_type": "INDEX"}).Str("uuid")
}

func TestAssetUploadRejections(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)
	img := pngImage(t, color.White)

	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "empty.png", "image/png", nil).
		ExpectProblem(http.StatusUnprocessableEntity, "the uploaded file is empty")
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "page.png", "image/png", []byte("<html><script>alert(1)</script></html>")).
		ExpectProblem(http.StatusUnprocessableEntity, "unsupported file type, upload a PNG, JPEG, GIF or WebP image")
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "doc.pdf", "image/png", []byte("%PDF-1.7\n")).
		ExpectProblem(http.StatusUnprocessableEntity, "unsupported file type")
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "notes.txt", "text/plain", []byte("hello")).
		Expect(http.StatusUnprocessableEntity)
	uploadAsset(t, cms, http.MethodPost, "/assets", other.UUID, "", "a.png", "image/png", img).
		ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")
	uploadAsset(t, cms, http.MethodPost, "/assets", "not-a-uuid", "", "a.png", "image/png", img).Expect(http.StatusUnprocessableEntity)
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, strings.Repeat("c", 256), "a.png", "image/png", img).Expect(http.StatusUnprocessableEntity)
	cms.Upload(http.MethodPost, "/assets", map[string]string{"company_uuid": company.UUID}).Expect(http.StatusUnprocessableEntity)
	cms.Post("/assets", H{"company_uuid": company.UUID}).Expect(http.StatusUnprocessableEntity)

	// One byte over 10 MiB, and far over.
	tooLarge := append(append([]byte{}, img...), make([]byte, 10*1024*1024+1-len(img))...)
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "big.png", "image/png", tooLarge).
		ExpectProblem(http.StatusRequestEntityTooLarge, "")
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "huge.png", "image/png", make([]byte, 12*1024*1024)).
		Expect(http.StatusRequestEntityTooLarge)
	// Exactly 10 MiB is fine.
	exact := append(append([]byte{}, img...), make([]byte, 10*1024*1024-len(img))...)
	uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "max.png", "image/png", exact).Expect(http.StatusCreated)

	if n := env.Count(t, "SELECT count(*) FROM assets WHERE company_uuid = $1", other.UUID); n != 0 {
		t.Fatalf("no asset may be created for another company, found %d", n)
	}
}

func TestAssetReplaceAndDelete(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)

	red, blue := pngImage(t, color.RGBA{R: 255, A: 255}), pngImage(t, color.RGBA{B: 255, A: 255})
	id := uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "logos", "red.png", "image/png", red).Expect(http.StatusCreated).Object().Str("uuid")
	harness.Create(t, cms, "/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#000000", "secondary_color": "#ffffff", "logo_asset_uuid": id})

	before := env.Auth(t, admin.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding").Str("logo_url")
	if !strings.HasPrefix(before, env.CDNURL+"/") {
		t.Fatalf("the logo is served from the CDN, got %q", before)
	}
	if status, body, header := fetch(t, env, before); status != http.StatusOK || !bytes.Equal(body, red) || header.Get("Cache-Control") != "public, max-age=31536000, immutable" {
		t.Fatalf("the CDN serves the logo without a token, immutably: %d %s", status, header.Get("Cache-Control"))
	}

	replaced := uploadAsset(t, cms, http.MethodPut, "/assets/"+id, company.UUID, "logos", "blue.png", "image/png", blue).Expect(http.StatusOK).Object()
	if replaced.Str("uuid") != id || replaced.Str("filename") != "blue.png" {
		t.Fatalf("a replaced asset keeps its UUID: %v", replaced)
	}
	if got := cms.Get("/assets/" + id + "/file").Expect(http.StatusOK).Body; !bytes.Equal(got, blue) {
		t.Fatal("the download serves the new file")
	}

	// A new file gets a new link, and the old file is removed.
	after := env.Auth(t, admin.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding").Str("logo_url")
	if after == before {
		t.Fatal("the logo link changes when the file is replaced, so caches don't serve the old one")
	}
	if status, body, _ := fetch(t, env, after); status != http.StatusOK || !bytes.Equal(body, blue) {
		t.Fatalf("the new link serves the new file, got %d", status)
	}
	if status, _, _ := fetch(t, env, before); status == http.StatusOK {
		t.Fatal("the old file is deleted from the CDN")
	}

	uploadAsset(t, cms, http.MethodPut, "/assets/"+id, other.UUID, "", "x.png", "image/png", blue).
		ExpectProblem(http.StatusUnprocessableEntity, "assets can't move to another company")
	uploadAsset(t, cms, http.MethodPut, "/assets/"+id, company.UUID, "", "x.txt", "image/png", []byte("text")).Expect(http.StatusUnprocessableEntity)
	uploadAsset(t, cms, http.MethodPut, "/assets/"+uuid.NewString(), company.UUID, "", "x.png", "image/png", blue).ExpectProblem(http.StatusNotFound, "asset not found")

	// Another company's asset doesn't exist for this admin.
	theirs := uploadAsset(t, env.AdminCMS(t), http.MethodPost, "/assets", other.UUID, "", "theirs.png", "image/png", red).Expect(http.StatusCreated).Object().Str("uuid")
	cms.Get("/assets/" + theirs).Expect(http.StatusNotFound)
	cms.Get("/assets/" + theirs + "/file").Expect(http.StatusNotFound)
	uploadAsset(t, cms, http.MethodPut, "/assets/"+theirs, other.UUID, "", "x.png", "image/png", blue).Expect(http.StatusNotFound)
	cms.Delete("/assets/" + theirs).Expect(http.StatusNotFound)

	// Deleting the logo leaves the branding without a logo, and removes the file.
	cms.Delete("/assets/" + id).Expect(http.StatusNoContent)
	cms.Get("/assets/" + id).Expect(http.StatusNotFound)
	cms.Get("/assets/" + id + "/file").Expect(http.StatusNotFound)
	branding := env.Auth(t, admin.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding")
	if !branding.IsNull("logo_asset_uuid") || !branding.IsNull("logo_url") {
		t.Fatalf("the branding loses its deleted logo: %v", branding)
	}
	harness.Eventually(t, 10*time.Second, "the deleted file to be removed from the CDN", func() error {
		if status, _, _ := fetch(t, env, after); status == http.StatusOK {
			return errStillThere
		}
		return nil
	})
}

var errStillThere = &stillThere{}

type stillThere struct{}

func (*stillThere) Error() string { return "still there" }

func TestCompanyBranding(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	cms := env.CMS(t, admin.Token)
	member := env.NewUser(t, company)

	theirLogo := uploadAsset(t, env.AdminCMS(t), http.MethodPost, "/assets", other.UUID, "", "theirs.png", "image/png", pngImage(t, color.Black)).
		Expect(http.StatusCreated).Object().Str("uuid")
	myLogo := uploadAsset(t, cms, http.MethodPost, "/assets", company.UUID, "", "mine.png", "image/png", pngImage(t, color.White)).
		Expect(http.StatusCreated).Object().Str("uuid")

	for label, body := range map[string]H{
		"short color":   {"company_uuid": company.UUID, "primary_color": "#fff", "secondary_color": "#000000"},
		"named color":   {"company_uuid": company.UUID, "primary_color": "red", "secondary_color": "#000000"},
		"no hash":       {"company_uuid": company.UUID, "primary_color": "0055a4", "secondary_color": "#000000"},
		"not hex":       {"company_uuid": company.UUID, "primary_color": "#gggggg", "secondary_color": "#000000"},
		"missing color": {"company_uuid": company.UUID, "primary_color": "#000000"},
	} {
		t.Run(label, func(t *testing.T) {
			cms.Post("/company-brandings", body).Expect(http.StatusUnprocessableEntity)
		})
	}
	cms.Post("/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#000000", "secondary_color": "#000000", "logo_asset_uuid": theirLogo}).
		ExpectProblem(http.StatusUnprocessableEntity, "the logo must be an asset of the same company")
	cms.Post("/company-brandings", H{"company_uuid": other.UUID, "primary_color": "#000000", "secondary_color": "#000000"}).
		ExpectProblem(http.StatusUnprocessableEntity, "a referenced resource does not exist")

	member.Token = env.Login(t, member.Email, member.Password)
	env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK) // cache it without branding

	branding := harness.Create(t, cms, "/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#0055A4", "secondary_color": "#FFCC00", "logo_asset_uuid": myLogo})
	if branding.Str("primary_color") != "#0055a4" || branding.Str("secondary_color") != "#ffcc00" {
		t.Fatalf("colors are stored in lower case: %v", branding)
	}
	id := branding.Str("uuid")
	cms.Post("/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#000000", "secondary_color": "#000000"}).
		ExpectProblem(http.StatusConflict, "company branding already exists")

	// Every member sees it at once, at login and in /me.
	me := env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding")
	if me.Str("primary_color") != "#0055a4" || me.Str("logo_asset_uuid") != myLogo || me.Str("logo_url") == "" {
		t.Fatalf("/me shows the new branding: %v", me)
	}
	login := env.Auth(t, "").Post("/login", H{"email": member.Email, "password": member.Password}).Expect(http.StatusOK).Object()
	if login.Obj("user").Obj("branding").Str("secondary_color") != "#ffcc00" {
		t.Fatalf("the login response has the branding: %v", login)
	}
	// Other companies don't.
	stranger := env.NewUser(t, other)
	if !env.Auth(t, stranger.Token).Get("/me").Expect(http.StatusOK).Object().IsNull("branding") {
		t.Fatal("another company has no branding")
	}

	cms.Put("/company-brandings/"+id, H{"company_uuid": other.UUID, "primary_color": "#000000", "secondary_color": "#000000"}).
		ExpectProblem(http.StatusUnprocessableEntity, "company branding can't move to another company")
	updated := cms.Put("/company-brandings/"+id, H{"company_uuid": company.UUID, "primary_color": "#111111", "secondary_color": "#222222"}).Expect(http.StatusOK).Object()
	if !updated.IsNull("logo_asset_uuid") {
		t.Fatalf("PUT replaces the branding, so leaving the logo out removes it: %v", updated)
	}
	if got := env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK).Object().Obj("branding"); got.Str("primary_color") != "#111111" || !got.IsNull("logo_url") {
		t.Fatalf("/me shows the update at once: %v", got)
	}

	// Another company's branding doesn't exist for this admin.
	theirs := harness.Create(t, env.AdminCMS(t), "/company-brandings", H{"company_uuid": other.UUID, "primary_color": "#000000", "secondary_color": "#000000"}).Str("uuid")
	cms.Get("/company-brandings/"+theirs).ExpectProblem(http.StatusNotFound, "company branding not found")
	cms.Delete("/company-brandings/" + theirs).Expect(http.StatusNotFound)
	if got := cms.Get("/company-brandings").Expect(http.StatusOK).Objects(); len(got) != 1 || got[0].Str("uuid") != id {
		t.Fatalf("only the own branding is listed: %v", got)
	}

	cms.Delete("/company-brandings/" + id).Expect(http.StatusNoContent)
	if !env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK).Object().IsNull("branding") {
		t.Fatal("a deleted branding is gone from /me at once")
	}
	// A new one can be made after deleting.
	harness.Create(t, cms, "/company-brandings", H{"company_uuid": company.UUID, "primary_color": "#333333", "secondary_color": "#444444"})
}
