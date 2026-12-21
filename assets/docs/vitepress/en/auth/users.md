# User Management

The dashboard handles the full account lifecycle: creation, role assignment, status control, password resets, and personal profile preferences.

## Account Statuses

| Status | Meaning | Sign-in Behavior |
| --- | --- | --- |
| `active` | Active | Normal login and API access |
| `inactive` | Pending activation | Self-registered account awaiting email verification |
| `frozen` | Frozen | Locked after repeated failures or frozen by an admin |
| `banned` | Banned | Blocked by an admin |
| `disabled` | Disabled | Access revoked while preserving history |

## Admin Operations

![Users List](../../images/users-list.png)

Administrators with `user_manager.edit` can manage accounts under `Users & Roles -> Users`:

- Create users with username, nickname, email, password, and role. Usernames must match `^[a-zA-Z0-9_-]{3,32}$`.
- Update nickname, email, role, and status.
- Reset user passwords directly.
- Ban or unfreeze accounts to clear lockouts immediately.
- Delete users along with their active sessions and push subscriptions.

## Registration Policy

Control self-registration inside `System Settings -> Security`:

- `allow_registration`: Toggle public registration. Defaults to `false`.
- `default_register_role_id`: Default role assigned to newly registered accounts. Defaults to `2`, corresponding to `user`.

When SMTP is enabled, self-registered users receive a one-time activation token and confirm via `POST /api/auth/activate`. Password resets follow the same token flow through `POST /api/auth/reset-password`.

## Personal Settings

![Personal Profile Settings](../../images/user-settings-profile.png)

Every signed-in user can open `Personal Settings` from the bottom of the sidebar to:

- Update nickname and email.
- Change password.
- Revoke all active sessions across devices by incrementing `token_version`.
- Configure TOTP two-factor authentication and WebAuthn passkeys. See [Auth Security](/en/auth/security).
