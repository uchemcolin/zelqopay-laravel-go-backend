// Auth handlers register users, issue bearer tokens, and run email OTP login. Password and OTP share the same token table.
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

type RegisterForm struct {
	Firstname  string `json:"firstname"`
	Middlename string `json:"middlename"`
	Lastname   string `json:"lastname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Password   string `json:"password"`
}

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

type LoginForm struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Device   string `json:"device"`
}

func (f *LoginForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Login, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

type OTPRequestForm struct {
	Email string `json:"email"`
}

func (f *OTPRequestForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email))
}

type OTPVerifyForm struct {
	Email  string `json:"email"`
	Code   string `json:"code"`
	Device string `json:"device"`
}

func (f *OTPVerifyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Code, rule.Required, rule.Size(6)),
	)
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.Email == "" && form.Phone == "" {
		return web.Fail(support.Unprocessable("email or phone is required"))
	}

	result, err := actions.Register(r, form.Firstname, form.Middlename, form.Lastname, form.Email, form.Phone, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(result)
}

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

func RequestOTP(r *web.Request) *web.Response {
	form, err := r.Validate[OTPRequestForm]()
	if err != nil {
		return web.Fail(err)
	}
	payload, err := actions.RequestOTP(r, form.Email, r.IP(), services.From(r).Debug)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(payload)
}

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

func Me(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
