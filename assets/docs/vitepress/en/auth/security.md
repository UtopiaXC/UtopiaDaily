# Auth Security

Utopia Daily combines Proof-of-Work challenges, lockout protection, revocable JWT sessions, TOTP two-factor authentication, and WebAuthn passkeys.

![Personal Security Settings](../../images/user-security.png)

## Proof-of-Work Captcha

![Login with PoW Verification](../../images/login.png)

Public authentication endpoints use a built-in PoW challenge instead of external captcha providers. Tune `pow_difficulty` under `System Settings -> Security`. The default value is `50000`.

Higher values raise the compute cost for automated credential stuffing. Balance the threshold against low-powered mobile devices.

## Brute-Force Lockout

Consecutive failed sign-in attempts are tracked per account in `failed_login_attempts`. Reaching the limit sets `lockout_until`.

- `max_login_attempts`: Allowed consecutive failures, defaulting to `5`.
- `lockout_minutes`: Lockout duration, defaulting to `15` minutes.

Administrators can clear any lockout instantly using the unfreeze action.

## Session & Token Policy

Authentication uses a short-lived Access Token paired with a long-lived Refresh Token backed by `user_sessions`:

- `jwt_access_minutes`: Access token lifetime, defaulting to `120` minutes.
- `jwt_refresh_days`: Refresh token lifetime, defaulting to `30` days.
- `token_version`: Incremented on logout-all, password change, or admin reset to invalidate all previously issued tokens immediately.

## TOTP Two-Factor Authentication

Users can enroll standard authenticator apps such as Authy, 1Password, or Google Authenticator under `Personal Settings -> Security`:

1. Start setup to generate a secret and `otpauth://` QR code.
2. Scan the QR code with your authenticator app.
3. Submit a valid 6-digit code to activate 2FA.

Once enabled, password logins require verification through `POST /api/auth/2fa/verify`.

## WebAuthn Passkeys

Passkeys support both hardware security keys and platform biometrics:

- Passwordless login via `POST /api/auth/passkey/login/begin` and `POST /api/auth/passkey/login/finish`.
- Secondary verification during password login when a passkey is enrolled.
- Register, rename, inspect last-used timestamps, and remove passkeys under `Personal Settings -> Security`.

> WebAuthn requires a secure context. Use HTTPS in production or `http://localhost:5197` for local development.

## Forced 2FA Policy

Enabling `security_force_2fa` under `System Settings -> Security` locks any user without TOTP configured onto the `Personal Settings -> Security` page until enrollment completes.
