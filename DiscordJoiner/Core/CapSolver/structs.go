package capsolver

import "net/http"

type Instance struct {
	Client    *http.Client
	ApiKey    string
	UserAgent string
	SiteKey   string
	Url       string
	TaskId    int
	RqData    string
}

type CapSolverPayload struct {
	ClientKey string `json:"clientKey"`
	Task      struct {
		Type                     string `json:"type"`
		WebsiteURL               string `json:"websiteURL"`
		WebsitePublicKey         string `json:"websitePublicKey"`
		FuncaptchaAPIJSSubdomain string `json:"funcaptchaApiJSSubdomain"`
		Data                     string `json:"data"`
		ProxyType                string `json:"proxyType"`
		ProxyAddress             string `json:"proxyAddress"`
		ProxyPort                int    `json:"proxyPort"`
		ProxyLogin               string `json:"proxyLogin"`
		ProxyPassword            string `json:"proxyPassword"`
		UserAgent                string `json:"userAgent"`
	} `json:"task"`
}
type CapSolverCreateTaskResponse struct {
	ErrorID          int    `json:"errorId"`
	ErrorCode        string `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
	TaskID           string `json:"taskId"`
	Status           string `json:"status"`
}

type CapSolverGetResPayload struct {
	ClientKey string `json:"clientKey"`
	TaskID    string `json:"taskId"`
}

type CapSolverGetRes struct {
	ErrorID          int    `json:"errorId"`
	ErrorCode        string `json:"errorCode"`
	ErrorDescription string `json:"errorDescription"`
	Status           string `json:"status"`
	Solution         struct {
		Token string `json:"gRecaptchaResponse"`
	} `json:"solution"`
	TaskID string `json:"taskId"`
}
