// KYC handlers accept a private document upload and later return a short-lived signed download URL.
package kyc

import (
	"os"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support"
)

func configDisk() string {
	if disk := os.Getenv("FILESYSTEM_DISK"); disk != "" {
		return disk
	}
	return "local"
}

type SubmitForm struct {
	DocumentType string      `json:"document_type"`
	Front        *web.Upload `json:"front"`
	Back         *web.Upload `json:"back"`
	Selfie       *web.Upload `json:"selfie"`
}

func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	submission, err := model.Query[models.KYCSubmission]().
		WhereEq("user_id", user.ID).
		OrderByDesc("created_at").
		First(r)
	if err != nil {
		return web.JSON(map[string]any{"kyc_status": user.KYCStatus, "submission": nil})
	}
	return web.JSON(map[string]any{"kyc_status": user.KYCStatus, "submission": submission})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Bind[SubmitForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.DocumentType == "" || form.Front == nil {
		return web.Fail(support.Unprocessable("document type and front image are required"))
	}

	disk := storage.Use(configDisk())
	front, err := form.Front.Store(r, disk, "kyc")
	if err != nil {
		return web.Fail(err)
	}

	var back, selfie *string
	if form.Back != nil {
		path, err := form.Back.Store(r, disk, "kyc")
		if err != nil {
			return web.Fail(err)
		}
		back = &path
	}
	if form.Selfie != nil {
		path, err := form.Selfie.Store(r, disk, "kyc")
		if err != nil {
			return web.Fail(err)
		}
		selfie = &path
	}

	submission, err := actions.SubmitKYC(r, *r.User[models.User](), form.DocumentType, front, back, selfie)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(submission)
}

func SignedURL(r *web.Request) *web.Response {
	user := r.User[models.User]()
	key := r.URL.Query().Get("key")
	if key == "" {
		return web.Fail(support.Unprocessable("key is required"))
	}

	submission, err := model.Query[models.KYCSubmission]().WhereEq("user_id", user.ID).OrderByDesc("created_at").First(r)
	if err != nil && !user.IsAdmin() {
		return web.Fail(support.NotFound("document not found"))
	}
	if !user.IsAdmin() {
		allowed := submission.DocumentFrontKey == key ||
			(submission.DocumentBackKey != nil && *submission.DocumentBackKey == key) ||
			(submission.SelfieKey != nil && *submission.SelfieKey == key)
		if !allowed {
			return web.Fail(support.Forbidden("you cannot access this document"))
		}
	}

	link, err := storage.Use(configDisk()).TemporaryURL(r, key, 5*time.Minute)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]string{"url": link})
}
