// Package auth registers users, issues bearer tokens, and runs email OTP login.
//
// Flow: POST /api/v1/auth/register or /login or /otp/request + /otp/verify
// writes a hashed API token and returns { token, user }. Password and OTP
// share the same token table. GET /api/v1/me returns the user already loaded
// from the Authorization bearer token.
//
// Constraints: register needs firstname, lastname, password, and at least one
// of email or phone. OTP request always returns the same public message so
// the endpoint does not reveal whether the email exists. debug_code is added
// only when APP_DEBUG is true and a matching user was found.
//
// Failure cases: 422 on validation or missing email/phone; 401 on bad
// password or invalid/expired OTP; 409 when email or phone is already taken.
// Auth routes are throttled separately from money and read traffic.
package auth

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/services"
	"app/support"
)

// RegisterForm is the JSON body for POST /api/v1/auth/register.
// Firstname, lastname, and password are required. Email and phone are each
// optional, but the handler rejects a body that omits both.
type RegisterForm struct {
	Firstname  string `json:"firstname"`
	Middlename string `json:"middlename"`
	Lastname   string `json:"lastname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password"`
}

// Rules validates RegisterForm. Password must be at least 8 characters.
// Phone, when present, must be an international number or a Nigerian local
// number. Email, when present, must be a valid address.
func (f *RegisterForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Firstname, rule.Required, rule.Max(80)),
		rule.Field(&f.Middlename, rule.Max(80)),
		rule.Field(&f.Lastname, rule.Required, rule.Max(80)),
		rule.Field(&f.Email, rule.Email),
		rule.Field(&f.Phone, rules.Phone{}),
		rule.Field(&f.Password, rule.Required, rule.Min(8)),
	)
}

// LoginForm is the JSON body for POST /api/v1/auth/login.
// Login is an email or phone. Device names the token row; empty becomes "api".
type LoginForm struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Device   string `json:"device"`
}

// Rules requires login and password. Device is optional.
func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

// OTPRequestForm is the JSON body for POST /api/v1/auth/otp/request.
type OTPRequestForm struct {
	Email string `json:"email"`
}

// Rules requires a well-formed email address.
func (f *OTPRequestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

// OTPVerifyForm is the JSON body for POST /api/v1/auth/otp/verify.
// Code must be the six-digit login challenge issued by RequestOTP.
type OTPVerifyForm struct {
	Email  string `json:"email"`
	Code   string `json:"code"`
	Device string `json:"device"`
}

// Rules requires email and a six-character code. Device is optional.
func (f *OTPVerifyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Code, rule.Required, rule.Size(6)),
	)
}

// Register creates the user, opens an NGN wallet, and returns 201 with a
// bearer token. Inputs come from RegisterForm. A duplicate email or phone
// returns 409. Missing both email and phone returns 422 even if validation
// otherwise passed.
func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}
	// Email and phone are individually optional in Rules, so this extra check
	// is required: an account with neither contact cannot log in later.
	if form.Email == "" && form.Phone == "" {
		return web.Fail(support.Unprocessable("email or phone is required"))
	}

	result, err := actions.Register(r, form.Firstname, form.Middlename, form.Lastname, form.Email, form.Phone, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(result)
}

// Login authenticates with email or phone plus password and returns 200 with
// a bearer token. Unknown login, inactive account, and wrong password all
// return 401 invalid credentials so the response does not distinguish them.
func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginForm]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := actions.LoginPassword(r, form.Login, form.Password, form.Device)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}

// RequestOTP stores a hashed login challenge and queues mail when the email
// belongs to a user. The public payload is always the same success message.
// When APP_DEBUG is true and the email matched a user, debug_code is included
// so local tests can complete the flow without reading mail. Production
// responses omit debug_code.
func RequestOTP(r *web.Request) *web.Response {
	form, err := r.Validate[OTPRequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	// Pass Debug so the action can attach debug_code only in debug mode.
	payload, err := actions.RequestOTP(r, form.Email, r.IP(), services.From(r).Debug)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(payload)
}

// VerifyOTP consumes the latest unused login challenge for the email and
// returns 200 with a bearer token. A missing, expired, over-attempted, or
// mismatched code returns 401. A successful verify also marks the email
// verified when it was not already.
func VerifyOTP(r *web.Request) *web.Response {
	form, err := r.Validate[OTPVerifyForm]()
	if err != nil {
		return web.Fail(err)
	}
	result, err := actions.VerifyOTP(r, form.Email, form.Code, form.Device)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(result)
}

// Me returns the authenticated user already resolved from the bearer token.
// Missing or invalid tokens never reach this handler; the route group
// responds 401 first.
func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
