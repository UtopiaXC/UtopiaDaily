# 认证安全

Utopia Daily 内置多层防护机制，涵盖人机校验、防暴力破解、令牌吊销、两步验证及无密码通行密钥。

![个人安全设置](../images/user-security.png)

## 工作量证明验证码

![登录界面 PoW 校验](../images/login.png)

登录及公开认证请求默认受 PoW 工作量证明验证码保护，无需依赖第三方外部验证码服务。管理员可在 `系统配置 -> 安全` 调整 `pow_difficulty`，默认值为 `50000`。

数值越大，浏览器前端计算校验哈希耗时越长，自动化脚本批量撞库成本越高。调整时需兼顾低性能移动设备的登录体验。

## 暴力破解防护

系统在账号维度记录连续登录失败次数 `failed_login_attempts`。达到阈值后自动写入锁定截止时间 `lockout_until`。

- `max_login_attempts`：连续允许失败的最大次数，默认为 `5`。
- `lockout_minutes`：触发锁定时长，默认为 `15` 分钟。

管理员可在用户管理页面随时执行解冻操作，立即清空锁定状态。

## 会话令牌策略

认证流程采用短效 Access Token 结合长效 Refresh Token 的双令牌机制，会话记录持久化至 `user_sessions` 表：

- `jwt_access_minutes`：访问令牌有效期，默认为 `120` 分钟。
- `jwt_refresh_days`：刷新令牌有效期，默认为 `30` 天。
- `token_version`：每个用户维护独立版本号。执行退出全部设备、修改密码或重置密码时会递增该值，历史签发的全部令牌立即失效。

## TOTP 两步验证

用户可在 `个人设置 -> 安全` 绑定标准 TOTP 动态口令应用，如 Authy、1Password、Google Authenticator。

1. 点击启用两步验证，后端生成密钥及 `otpauth://` 二维码。
2. 使用验证器应用扫描二维码。
3. 输入应用生成的 6 位动态验证码完成校验激活。

激活后，密码登录需通过 `POST /api/auth/2fa/verify` 提交动态码方可签发正式会话。关闭两步验证同样需要验证当前账号密码或动态码。

## WebAuthn Passkey 通行密钥

系统支持基于 WebAuthn 标准的 Passkey 硬件密钥或系统生物识别凭证：

- 无密码登录：在登录页点击通行密钥登录，依次调用 `POST /api/auth/passkey/login/begin` 及 `POST /api/auth/passkey/login/finish` 完成认证。
- 二次验证：已开启 TOTP 或绑定 Passkey 的用户，在输入密码后可直接使用通行密钥完成二次确认。
- 凭证管理：在 `个人设置 -> 安全` 支持注册新密钥、重命名密钥、查看上次使用时间及删除旧密钥。

> WebAuthn 规范要求在安全上下文运行。生产环境请通过 HTTPS 域名访问站点；本地调试时可使用 `http://localhost:5197`。

## 强制全员两步验证

管理员可在 `系统配置 -> 安全` 开启 `security_force_2fa`。开启后，尚未启用 TOTP 的用户在登录后台时会被自动锁定至 `个人设置 -> 安全` 页面，必须完成两步验证绑定后方可访问其他后台模块。
