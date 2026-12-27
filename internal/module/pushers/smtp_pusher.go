package pushers

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
)

type SMTPPushModule struct{}

func NewSMTPPushModule() *SMTPPushModule {
	return &SMTPPushModule{}
}

func (s *SMTPPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "smtp_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: "0.0.2",
		Author:  "UtopiaXC",
	}
}

func (s *SMTPPushModule) ConfigSchema() []module.ConfigFieldSpec {
	overrideCond := &module.FieldConditionSpec{Field: "override_smtp", Operator: "equals", Value: "true"}
	return []module.ConfigFieldSpec{
		{Key: "override_smtp", Type: "bool", DefaultValue: "false", OverrideSystem: true, SortOrder: 1},
		{Key: "smtp_host", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 2},
		{Key: "smtp_port", Type: "int", DefaultValue: "587", VisibleWhen: overrideCond, SortOrder: 3},
		{Key: "smtp_encryption", Type: "select", DefaultValue: "tls", Options: []string{"tls", "ssl", "none"}, VisibleWhen: overrideCond, SortOrder: 4},
		{Key: "smtp_user", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 5},
		{Key: "smtp_password", Type: "password", DefaultValue: "", Secret: true, VisibleWhen: overrideCond, SortOrder: 6},
		{Key: "smtp_from", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 7},
		{Key: "smtp_from_name", Type: "string", DefaultValue: "Utopia Daily", VisibleWhen: overrideCond, SortOrder: 8},
	}
}

func (s *SMTPPushModule) UserConfigSchema() []module.ConfigFieldSpec {
	overrideCond := &module.FieldConditionSpec{Field: "override_smtp", Operator: "equals", Value: "true"}
	return []module.ConfigFieldSpec{
		{Key: "recipient", Type: "string", DefaultValue: "", DefaultFrom: "user_email", SortOrder: 1},
		{Key: "override_smtp", Type: "bool", DefaultValue: "false", SortOrder: 2},
		{Key: "smtp_host", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 3},
		{Key: "smtp_port", Type: "int", DefaultValue: "587", VisibleWhen: overrideCond, SortOrder: 4},
		{Key: "smtp_encryption", Type: "select", DefaultValue: "tls", Options: []string{"tls", "ssl", "none"}, VisibleWhen: overrideCond, SortOrder: 5},
		{Key: "smtp_user", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 6},
		{Key: "smtp_password", Type: "password", DefaultValue: "", Secret: true, VisibleWhen: overrideCond, SortOrder: 7},
		{Key: "smtp_from", Type: "string", DefaultValue: "", VisibleWhen: overrideCond, SortOrder: 8},
		{Key: "smtp_from_name", Type: "string", DefaultValue: "Utopia Daily", VisibleWhen: overrideCond, SortOrder: 9},
	}
}

func (s *SMTPPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (s *SMTPPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.smtp_pusher.name":                        "SMTP 邮件推送",
			"module.smtp_pusher.description":                 "通过 SMTP 协议将新闻摘要投递至个人订阅邮箱",
			"module.smtp_pusher.config.recipient.desc":       "收件人邮箱",
			"module.smtp_pusher.config.recipient.hint":       "留空则使用当前账号绑定的邮箱",
			"module.smtp_pusher.config.override_smtp.desc":   "覆盖默认 SMTP 配置",
			"module.smtp_pusher.config.override_smtp.hint":   "开启后使用下方独立的 SMTP 服务器参数",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP 服务器",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP 端口",
			"module.smtp_pusher.config.smtp_encryption.desc": "加密方式",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP 用户名",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP 密码",
			"module.smtp_pusher.config.smtp_from.desc":       "发件人邮箱",
			"module.smtp_pusher.config.smtp_from_name.desc":  "发件人名称",
		},
		"en_US": {
			"module.smtp_pusher.name":                        "SMTP Email Push",
			"module.smtp_pusher.description":                 "Delivers news digests via SMTP email transport",
			"module.smtp_pusher.config.recipient.desc":       "Recipient Email",
			"module.smtp_pusher.config.recipient.hint":       "Leave blank to use your account's bound email address",
			"module.smtp_pusher.config.override_smtp.desc":   "Override Default SMTP",
			"module.smtp_pusher.config.override_smtp.hint":   "Use the custom SMTP settings below instead of default SMTP",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP Host",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP Port",
			"module.smtp_pusher.config.smtp_encryption.desc": "Encryption",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP Username",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP Password",
			"module.smtp_pusher.config.smtp_from.desc":       "Sender Email",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Sender Name",
		},
		"zh_TW": {
			"module.smtp_pusher.name":                        "SMTP 電子郵件推送",
			"module.smtp_pusher.description":                 "透過 SMTP 協定將新聞摘要投遞至個人訂閱信箱",
			"module.smtp_pusher.config.recipient.desc":       "收件人信箱",
			"module.smtp_pusher.config.recipient.hint":       "留空則使用目前帳號綁定的信箱",
			"module.smtp_pusher.config.override_smtp.desc":   "覆寫預設 SMTP 設定",
			"module.smtp_pusher.config.override_smtp.hint":   "開啟後使用下方獨立的 SMTP 伺服器參數",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP 伺服器",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP 連接埠",
			"module.smtp_pusher.config.smtp_encryption.desc": "加密方式",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP 使用者名稱",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP 密碼",
			"module.smtp_pusher.config.smtp_from.desc":       "寄件人信箱",
			"module.smtp_pusher.config.smtp_from_name.desc":  "寄件人名稱",
		},
		"ja_JP": {
			"module.smtp_pusher.name":                        "SMTP メール配信",
			"module.smtp_pusher.description":                 "SMTP プロトコル経由でニュースダイジェストを指定メールアドレスへ配信します",
			"module.smtp_pusher.config.recipient.desc":       "受信先メールアドレス",
			"module.smtp_pusher.config.recipient.hint":       "空欄の場合はアカウントに紐付くメールアドレスを使用します",
			"module.smtp_pusher.config.override_smtp.desc":   "システム SMTP 設定を上書き",
			"module.smtp_pusher.config.override_smtp.hint":   "有効にすると下の個別 SMTP サーバー設定を使用します",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP ホスト",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP ポート",
			"module.smtp_pusher.config.smtp_encryption.desc": "暗号化方式",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP ユーザー名",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP パスワード",
			"module.smtp_pusher.config.smtp_from.desc":       "送信元メールアドレス",
			"module.smtp_pusher.config.smtp_from_name.desc":  "送信元名",
		},
		"ko_KR": {
			"module.smtp_pusher.name":                        "SMTP 이메일 발송",
			"module.smtp_pusher.description":                 "SMTP 프로토콜을 통해 구독 이메일로 뉴스 요약을 발송합니다",
			"module.smtp_pusher.config.recipient.desc":       "수신자 이메일",
			"module.smtp_pusher.config.recipient.hint":       "비워두면 계정에 등록된 이메일을 사용합니다",
			"module.smtp_pusher.config.override_smtp.desc":   "시스템 SMTP 설정 재정의",
			"module.smtp_pusher.config.override_smtp.hint":   "활성화하면 아래의 독립적인 SMTP 서버 설정을 사용합니다",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP 호스트",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP 포트",
			"module.smtp_pusher.config.smtp_encryption.desc": "암호화 방식",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP 사용자 이름",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP 비밀번호",
			"module.smtp_pusher.config.smtp_from.desc":       "발신자 이메일",
			"module.smtp_pusher.config.smtp_from_name.desc":  "발신자 이름",
		},
		"fr_FR": {
			"module.smtp_pusher.name":                        "Envoi e-mail SMTP",
			"module.smtp_pusher.description":                 "Diffuse les synthèses d'actualités par e-mail via le protocole SMTP",
			"module.smtp_pusher.config.recipient.desc":       "Adresse destinataire",
			"module.smtp_pusher.config.recipient.hint":       "Laissez vide pour utiliser l'e-mail lié au compte",
			"module.smtp_pusher.config.override_smtp.desc":   "Remplacer le SMTP système",
			"module.smtp_pusher.config.override_smtp.hint":   "Utilise les paramètres SMTP ci-dessous à la place de ceux du système",
			"module.smtp_pusher.config.smtp_host.desc":       "Hôte SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Port SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Chiffrement",
			"module.smtp_pusher.config.smtp_user.desc":       "Nom d'utilisateur SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Mot de passe SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "Adresse d'expéditeur",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Nom d'expéditeur",
		},
		"de_DE": {
			"module.smtp_pusher.name":                        "SMTP E-Mail-Versand",
			"module.smtp_pusher.description":                 "Versendet Nachrichtenzusammenfassungen per SMTP an Abonnenten",
			"module.smtp_pusher.config.recipient.desc":       "Empfängeradresse",
			"module.smtp_pusher.config.recipient.hint":       "Leer lassen, um die Kontoadresse zu verwenden",
			"module.smtp_pusher.config.override_smtp.desc":   "System-SMTP überschreiben",
			"module.smtp_pusher.config.override_smtp.hint":   "Verwendet die nachstehenden SMTP-Einstellungen statt des System-SMTP",
			"module.smtp_pusher.config.smtp_host.desc":       "SMTP-Host",
			"module.smtp_pusher.config.smtp_port.desc":       "SMTP-Port",
			"module.smtp_pusher.config.smtp_encryption.desc": "Verschlüsselung",
			"module.smtp_pusher.config.smtp_user.desc":       "SMTP-Benutzername",
			"module.smtp_pusher.config.smtp_password.desc":   "SMTP-Passwort",
			"module.smtp_pusher.config.smtp_from.desc":       "Absenderadresse",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Absendername",
		},
		"ru_RU": {
			"module.smtp_pusher.name":                        "Отправка по SMTP",
			"module.smtp_pusher.description":                 "Доставляет новостные дайджесты по электронной почте через SMTP",
			"module.smtp_pusher.config.recipient.desc":       "Адрес получателя",
			"module.smtp_pusher.config.recipient.hint":       "Оставьте пустым, чтобы использовать привязанный e-mail аккаунта",
			"module.smtp_pusher.config.override_smtp.desc":   "Переопределить системный SMTP",
			"module.smtp_pusher.config.override_smtp.hint":   "Использовать параметры SMTP ниже вместо системных настроек",
			"module.smtp_pusher.config.smtp_host.desc":       "Сервер SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Порт SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Шифрование",
			"module.smtp_pusher.config.smtp_user.desc":       "Имя пользователя SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Пароль SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "Адрес отправителя",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Имя отправителя",
		},
		"it_IT": {
			"module.smtp_pusher.name":                        "Invio email SMTP",
			"module.smtp_pusher.description":                 "Invia le rassegne stampa agli iscritti tramite protocollo SMTP",
			"module.smtp_pusher.config.recipient.desc":       "Email destinatario",
			"module.smtp_pusher.config.recipient.hint":       "Lascia vuoto per usare l'email collegata all'account",
			"module.smtp_pusher.config.override_smtp.desc":   "Sostituisci SMTP di sistema",
			"module.smtp_pusher.config.override_smtp.hint":   "Usa le impostazioni SMTP seguenti invece di quelle di sistema",
			"module.smtp_pusher.config.smtp_host.desc":       "Host SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Porta SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Crittografia",
			"module.smtp_pusher.config.smtp_user.desc":       "Nome utente SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Password SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "Email mittente",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Nome mittente",
		},
		"es_ES": {
			"module.smtp_pusher.name":                        "Envío por correo SMTP",
			"module.smtp_pusher.description":                 "Envía resúmenes de noticias mediante el protocolo SMTP",
			"module.smtp_pusher.config.recipient.desc":       "Correo del destinatario",
			"module.smtp_pusher.config.recipient.hint":       "Déjalo vacío para usar el correo vinculado a la cuenta",
			"module.smtp_pusher.config.override_smtp.desc":   "Anular SMTP del sistema",
			"module.smtp_pusher.config.override_smtp.hint":   "Usa los ajustes SMTP siguientes en lugar del SMTP del sistema",
			"module.smtp_pusher.config.smtp_host.desc":       "Servidor SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Puerto SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Cifrado",
			"module.smtp_pusher.config.smtp_user.desc":       "Usuario SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Contraseña SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "Correo del remitente",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Nombre del remitente",
		},
		"pt_PT": {
			"module.smtp_pusher.name":                        "Envio de e-mail SMTP",
			"module.smtp_pusher.description":                 "Entrega resumos de notícias por correio eletrónico através de SMTP",
			"module.smtp_pusher.config.recipient.desc":       "E-mail do destinatário",
			"module.smtp_pusher.config.recipient.hint":       "Deixe vazio para usar o e-mail associado à conta",
			"module.smtp_pusher.config.override_smtp.desc":   "Substituir SMTP do sistema",
			"module.smtp_pusher.config.override_smtp.hint":   "Utiliza os parâmetros SMTP abaixo em vez da configuração do sistema",
			"module.smtp_pusher.config.smtp_host.desc":       "Servidor SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Porta SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Encriptação",
			"module.smtp_pusher.config.smtp_user.desc":       "Utilizador SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Palavra-passe SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "E-mail do remetente",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Nome do remetente",
		},
		"pt_BR": {
			"module.smtp_pusher.name":                        "Envio de e-mail SMTP",
			"module.smtp_pusher.description":                 "Entrega resumos de notícias por e-mail usando transporte SMTP",
			"module.smtp_pusher.config.recipient.desc":       "E-mail do destinatário",
			"module.smtp_pusher.config.recipient.hint":       "Deixe em branco para usar o e-mail vinculado à conta",
			"module.smtp_pusher.config.override_smtp.desc":   "Substituir SMTP do sistema",
			"module.smtp_pusher.config.override_smtp.hint":   "Usa as configurações SMTP abaixo no lugar do SMTP do sistema",
			"module.smtp_pusher.config.smtp_host.desc":       "Servidor SMTP",
			"module.smtp_pusher.config.smtp_port.desc":       "Porta SMTP",
			"module.smtp_pusher.config.smtp_encryption.desc": "Criptografia",
			"module.smtp_pusher.config.smtp_user.desc":       "Usuário SMTP",
			"module.smtp_pusher.config.smtp_password.desc":   "Senha SMTP",
			"module.smtp_pusher.config.smtp_from.desc":       "E-mail do remetente",
			"module.smtp_pusher.config.smtp_from_name.desc":  "Nome do remetente",
		},
	}
}

func (s *SMTPPushModule) resolveMailer(cfg module.ConfigAccessor) *mailer.Mailer {
	if cfg.GetBool("override_smtp") {
		return mailer.NewMailer(mailer.Config{
			Enabled:    true,
			Host:       cfg.GetString("smtp_host"),
			Port:       cfg.GetInt("smtp_port", 587),
			Encryption: cfg.GetString("smtp_encryption"),
			User:       cfg.GetString("smtp_user"),
			Password:   cfg.GetString("smtp_password"),
			From:       cfg.GetString("smtp_from"),
			FromName:   cfg.GetString("smtp_from_name"),
		})
	}

	port, _ := strconv.Atoi(cfg.GetSystemConfig("smtp_port"))
	if port <= 0 {
		port = 587
	}
	return mailer.NewMailer(mailer.Config{
		Enabled:    cfg.GetSystemConfig("smtp_enabled") == "true",
		Host:       cfg.GetSystemConfig("smtp_host"),
		Port:       port,
		Encryption: cfg.GetSystemConfig("smtp_encryption"),
		User:       cfg.GetSystemConfig("smtp_user"),
		Password:   cfg.GetSystemConfig("smtp_password"),
		From:       cfg.GetSystemConfig("smtp_from"),
		FromName:   cfg.GetSystemConfig("smtp_from_name"),
	})
}

func userCfgString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func userCfgBool(m map[string]any, key string) bool {
	if m == nil {
		return false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "true" || s == "1"
	default:
		return false
	}
}

func userCfgInt(m map[string]any, key string, fallback int) int {
	if m == nil {
		return fallback
	}
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	switch t := v.(type) {
	case int:
		if t > 0 {
			return t
		}
	case float64:
		if int(t) > 0 {
			return int(t)
		}
	case string:
		if n, err := strconv.Atoi(strings.TrimSpace(t)); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func (s *SMTPPushModule) resolveMailerWithUser(cfg module.ConfigAccessor, userCfg map[string]any) *mailer.Mailer {
	if userCfgBool(userCfg, "override_smtp") {
		return mailer.NewMailer(mailer.Config{
			Enabled:    true,
			Host:       userCfgString(userCfg, "smtp_host"),
			Port:       userCfgInt(userCfg, "smtp_port", 587),
			Encryption: userCfgString(userCfg, "smtp_encryption"),
			User:       userCfgString(userCfg, "smtp_user"),
			Password:   userCfgString(userCfg, "smtp_password"),
			From:       userCfgString(userCfg, "smtp_from"),
			FromName:   userCfgString(userCfg, "smtp_from_name"),
		})
	}
	return s.resolveMailer(cfg)
}

func (s *SMTPPushModule) Push(ctx context.Context, taskKey string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	recipient := userCfgString(payload.UserConfig, "recipient")
	if recipient == "" {
		recipient = strings.TrimSpace(payload.Recipient)
	}
	if recipient == "" && payload.User != nil {
		recipient = strings.TrimSpace(payload.User.Email)
	}
	if recipient == "" {
		return errors.New("recipient address is empty")
	}
	title := strings.TrimSpace(payload.Title)
	if title == "" {
		title = "Daily Digest"
	}
	siteName := cfg.GetSystemConfig("server_name")
	m := s.resolveMailerWithUser(cfg, payload.UserConfig)
	if payload.Rendered != nil && strings.TrimSpace(payload.Rendered.HTML) != "" {
		subj := payload.Rendered.Subject
		if subj == "" {
			subj = title
		}
		textBody := payload.Rendered.Text
		if textBody == "" {
			textBody = payload.Rendered.Markdown
		}
		return m.SendHTML(recipient, subj, payload.Rendered.HTML, textBody)
	}
	subject, htmlBody, textBody := mailer.RenderNewsDigestEmail(siteName, title, payload.Articles)
	return m.SendHTML(recipient, subject, htmlBody, textBody)
}

func (s *SMTPPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	m := s.resolveMailer(cfg)
	if err := m.TestConnection(); err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	recipient := strings.TrimSpace(cfg.GetString("test_recipient"))
	if recipient != "" {
		siteName := cfg.GetSystemConfig("server_name")
		subj, htmlBody, textBody := mailer.RenderTestEmail(siteName)
		if err := m.SendHTML(recipient, subj, htmlBody, textBody); err != nil {
			return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
		}
	}
	return module.TestResult{Success: true, MessageKey: "module.test.passed"}
}
