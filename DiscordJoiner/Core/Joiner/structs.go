package joiner

import (
	tls_client "github.com/bogdanfinn/tls-client"
)

type Config struct {
	License        string `json:"license"`
	Threads        int    `json:"threads"`
	Proxyless      bool   `json:"proxyless"`
	APIKey         string `json:"apiKey"`
	Fingerprinting struct {
		UserAgent     string `json:"userAgent"`
		ChromeVersion string `json:"chromeVersion"`
		ClientTimeout int    `json:"clientTimeout"`
	} `json:"fingerprinting"`
}

type Instance struct {
	Client                        tls_client.HttpClient
	OS                            string
	Token                         string
	SechChUa                      string
	UserAgent                     string
	Invite                        string
	GuildId, ChannelId            string
	BuildNumber                   string
	SuperProperties               string
	ContextProperties             string
	RqData, RqToken, SiteKey, Url string
}

type ServerInfo struct {
	Code      string      `json:"code"`
	Type      int         `json:"type"`
	ExpiresAt interface{} `json:"expires_at"`
	Guild     struct {
		ID                       string      `json:"id"`
		Name                     string      `json:"name"`
		Splash                   interface{} `json:"splash"`
		Banner                   string      `json:"banner"`
		Description              interface{} `json:"description"`
		Icon                     string      `json:"icon"`
		Features                 []string    `json:"features"`
		VerificationLevel        int         `json:"verification_level"`
		VanityURLCode            string      `json:"vanity_url_code"`
		PremiumSubscriptionCount int         `json:"premium_subscription_count"`
		Nsfw                     bool        `json:"nsfw"`
		NsfwLevel                int         `json:"nsfw_level"`
	} `json:"guild"`
	Channel struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Type int    `json:"type"`
	} `json:"channel"`
	ApproximateMemberCount   int `json:"approximate_member_count"`
	ApproximatePresenceCount int `json:"approximate_presence_count"`
}

type CaptchaOnJoin struct {
	CaptchaKey     []string `json:"captcha_key"`
	CaptchaSitekey string   `json:"captcha_sitekey"`
	CaptchaService string   `json:"captcha_service"`
	CaptchaRqdata  string   `json:"captcha_rqdata"`
	CaptchaRqtoken string   `json:"captcha_rqtoken"`
}
