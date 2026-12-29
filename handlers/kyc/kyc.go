// Package kyc accepts identity documents and later returns a short-lived
// signed download URL.
//
// Flow: GET /api/v1/kyc returns the caller's latest submission and KYC
// status. POST /api/v1/kyc stores front (required), back, and selfie files
// on the private disk and opens a pending review. GET /api/v1/kyc/document
// issues a five-minute signed URL for one stored key.
//
// Constraints: files stay on FILESYSTEM_DISK (default local), not a public
// URL. A user may have only one pending submission. Admins may request a
// signed URL for a key that is not on their own latest submission.
//
// Failure cases: 401 without a valid token; 422 when document type, front
// image, or key is missing; 403 when a non-admin asks for a key that is
// not on their submission; 404 when a non-admin has no submission; 409
// when a submission is already pending or the user is already verified.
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

// SubmitForm is the multipart body for POST /api/v1/kyc. DocumentType and
// Front are required. Back and Selfie are optional uploads.
type SubmitForm struct {
	DocumentType string      `json:"document_type"`
	Front        *web.Upload `json:"front"`
	Back         *web.Upload `json:"back"`
	Selfie       *web.Upload `json:"selfie"`
}

// Show returns the caller's KYC status and latest submission. When the user
// has never submitted, submission is null and the status still comes from
// the user row. Success is 200.
func Show(r *web.Request) *web.Response {
	user := r.User[models.User]()
	submission, err := model.Query[models.KYCSubmission]().
		WhereEq("user_id", user.ID).
		OrderByDesc("created_at").
		First(r)
	if err != nil {
		// No row is a normal empty state, not a 404.
		return web.JSON(map[string]any{"kyc_status": user.KYCStatus, "submission": nil})
	}
	return web.JSON(map[string]any{"kyc_status": user.KYCStatus, "submission": submission})
}

// Store uploads KYC files to the private disk and returns 201 with the
// pending submission. Missing document type or front image returns 422.
// A pending or already-verified user receives 409 from the action.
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

// SignedURL returns a five-minute temporary URL for a stored KYC object key.
// Missing key returns 422. A non-admin with no submission returns 404. A
// non-admin whose latest submission does not own the key returns 403.
// Admins skip the ownership check so review screens can open any document.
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
		// Signed URLs are only issued for keys on the caller's latest submission.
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
