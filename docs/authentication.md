# Authentication

Auth is Laravel's session plus a Nuxt route middleware that your app writes. Put the routes in the `web` group, which has the session. Because the pages and the routes share one origin, Laravel's session cookie works as is: no CORS, no second origin. Over HTTPS, `localhost` or `127.0.0.1`, a `POST` needs no CSRF token; elsewhere, see [How it works](how-it-works.md).

The login route is `/api/login`, a path with no Nuxt page, so that opening `/login` in the browser still gets Nuxt's login page. With the package's fallback, a `POST`-only `/login` route would answer `405` to it.

On the Laravel side, a login route that answers `204` and a route that returns the signed-in user:

<details open>
<summary><strong>Laravel Go</strong></summary>

```go
// handlers/sessions/sessions.go
package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

// Store logs the user in. Wrong credentials are a 422.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, form.Email, form.Password, false); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

// User returns the signed-in user.
func User(r *web.Request) *web.Response {
	return web.JSON(r.User[models.User]())
}
```

```go
// routes/web.go, inside Web
route.Post("/api/login", sessions.Store)
route.Middleware(auth.Authenticate{}).Get("/api/user", sessions.User)
```

</details>

<details>
<summary><strong>Laravel Rust</strong></summary>

```rust
// src/http/handlers/sessions.rs (add `pub mod sessions;` to src/http/handlers/mod.rs)
use laravel::auth::{Auth, Authenticated};
use laravel::hash::Password;
use laravel::http::{Json, StatusCode};
use laravel::prelude::*;

use crate::models::User;

#[laravel::input]
#[validate(anyone)]
pub struct Login {
    #[transform(lowercase)]
    #[validate(required, email)]
    email: String,
    #[validate(required)]
    password: Password,
}

/// Logs the user in. Wrong credentials are a `422`.
pub async fn store(auth: Auth<User>, form: Valid<Login>) -> laravel::Result<StatusCode> {
    auth.attempt(&form.email, &form.password).await?;

    Ok(StatusCode::NO_CONTENT)
}

/// The signed-in user.
pub async fn user(Authenticated(user): Authenticated<User>) -> Json<User> {
    Json(user)
}
```

```rust
// src/routes/web.rs
use laravel::auth::Authenticate;

use crate::http::handlers::sessions;

route.post("/api/login", sessions::store);
route.middleware(Authenticate).group(|route| {
    route.get("/api/user", sessions::user);
});
```

</details>

On the Nuxt side, a route middleware asks for the user. Guests get a `401` from `/api/user`, since the request asks for JSON:

```ts
// resources/nuxt/app/middleware/auth.ts
export default defineNuxtRouteMiddleware(async () => {
  const user = await $fetch('/api/user', { headers: { accept: 'application/json' } }).catch(() => null)
  if (!user) return navigateTo('/login')
})
```

```vue
<!-- resources/nuxt/app/pages/dashboard.vue -->
<script setup lang="ts">
definePageMeta({ middleware: 'auth' })
</script>
```

Pages using this middleware must be rendered in the browser, with `ssr: false` in `routeRules` (one rule such as `'/dashboard/**': { ssr: false }` covers a path and the pages under it); otherwise `nuxt generate` runs the middleware at build time, as a guest, and bakes in the redirect.

The login page posts with `$fetch('/api/login', { method: 'POST', body: { email, password } })`. Wrong credentials are a `422` with the error on `email`. Over plain HTTP on a host such as `my-app.test`, the page also sends the `X-XSRF-TOKEN` header, after calling a `web` route such as `/api/user` to get the cookie (see [How it works](how-it-works.md)). To have Laravel refuse the page itself to guests, combine this with [routing pages yourself](routing-pages-yourself.md).
