package joiner

import (
	"encoding/base64"
	"fmt"
	"io"
	"strings"

	http "github.com/bogdanfinn/fhttp"
)

func (in *Instance) AddHeaders(common bool, headers map[string]string, req *http.Request) {
	if common {
		for k, v := range map[string]string{
			`authority`:                 `discord.com`,
			`accept`:                    `text/html,application/xhtml+xml,application/xml;q=0.9,image/avif,image/webp,image/apng,*/*;q=0.8,application/signed-exchange;v=b3;q=0.9`,
			`accept-language`:           `en-US,en`,
			`dnt`:                       `1`,
			`sec-ch-ua-mobile`:          `?0`,
			`sec-fetch-dest`:            `document`,
			`sec-fetch-mode`:            `navigate`,
			`sec-fetch-site`:            `none`,
			`sec-fetch-user`:            `?1`,
			`upgrade-insecure-requests`: `1`,
			`user-agent`:                in.UserAgent,
		} {
			req.Header.Set(k, v)
		}
	}

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	if in.OS != "" {
		req.Header.Set(`sec-ch-ua-platform`, `"`+in.OS+`"`)
	}

	if in.SechChUa != "" {
		req.Header.Set("sec-ch-ua", `"Not?A_Brand";v="8", "Chromium";v="`+in.SechChUa+`", "Google Chrome";v="`+in.SechChUa+`"`)
	}
}

func (in *Instance) GetBuildNumber(js string) (string, error) {
	req, err := http.NewRequest("GET", "https://discord.com/assets/"+js, nil)

	if err != nil {
		return "", err
	}

	in.AddHeaders(true, map[string]string{}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return "", err
	}

	if !Ok(resp.StatusCode) {
		return "", fmt.Errorf("could not get build number, Status Code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return "", err
	}

	buildNumber := strings.Split(strings.Split(string(bodyText), `Build Number: ").concat("`)[1], `"`)[0]

	return buildNumber, nil
}

func (in *Instance) BuildBase64() {
	var OS, Browser string

	if strings.Contains(in.UserAgent, "Windows") {
		OS = "Windows"
	} else {
		OS = "Mac OS X"
	}

	if strings.Contains(in.UserAgent, "Chrome") {
		Browser = "Chrome"
	} else if strings.Contains(in.UserAgent, "Firefox") {
		Browser = "Firefox"
	} else if strings.Contains(in.UserAgent, "OPR") {
		Browser = "Chrome"
	} else if strings.Contains(in.UserAgent, "Safari") {
		Browser = "Safari"
	}

	toEncode := []byte(`{"os":"` + OS + `","browser":"` + Browser + `","device":"","system_locale":"en-US,en","browser_user_agent":"` + in.UserAgent + `","browser_version":"` + in.SechChUa + `.0.0.0","os_version":"10.15.7","referrer":"","referring_domain":"","referrer_current":"","referring_domain_current":"","release_channel":"stable","client_build_number":` + in.BuildNumber + `,"client_event_source":null}`)
	in.SuperProperties = base64.StdEncoding.EncodeToString(toEncode)
	toEncode = []byte(`{"location":"Join Guild","location_guild_id":"` + in.GuildId + `","location_channel_id":"` + in.ChannelId + `","location_channel_type":0}`)
	in.ContextProperties = base64.StdEncoding.EncodeToString(toEncode)
}

func Ok(n int) bool {
	for _, v := range []int{200, 201, 204} {
		if v == n {
			return true
		}
	}

	return false
}
