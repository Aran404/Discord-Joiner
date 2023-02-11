package joiner

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"

	http "github.com/Danny-Dasilva/fhttp"
)

func (in *Instance) JoinServer() (int, error) {
	var Captcha CaptchaOnJoin

	data := strings.NewReader("{}")
	req, err := http.NewRequest("POST", "https://discord.com/api/v9/invites/"+in.Invite, data)

	if err != nil {
		return -1, err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`referer`:              `https://discord.com/channels/@me`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	fmt.Println(req.Header)

	resp, err := in.Client.Do(req)

	if err != nil {
		return -1, err
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return -1, err
	}

	if strings.Contains(string(bodyText), "You need to update your app to join this server.") {
		json.Unmarshal(bodyText, &Captcha)
		in.RqData = Captcha.CaptchaRqdata
		in.RqToken = Captcha.CaptchaRqtoken
		in.SiteKey = Captcha.CaptchaSitekey
		in.Url = "https://discord.com/api/v9/invites/" + in.Invite
		return 405, nil
	}

	if err != nil {
		return -1, err
	}

	return resp.StatusCode, nil
}

func (in *Instance) SubmitCaptcha(s string) (int, error) {
	data := strings.NewReader(`{"captcha_key":"` + s + `","captcha_rqtoken":"` + in.RqToken + `"}`)
	req, err := http.NewRequest("POST", "https://discord.com/api/v9/invites/"+in.Invite, data)

	if err != nil {
		return -1, err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:            `discord.com`,
		`accept`:               `*/*`,
		`accept-language`:      `en-US,en`,
		`authorization`:        in.Token,
		`content-type`:         `application/json`,
		`dnt`:                  `1`,
		`origin`:               `https://discord.com`,
		`referer`:              `https://discord.com/channels/@me`,
		`sec-ch-ua-mobile`:     `?0`,
		`sec-fetch-dest`:       `empty`,
		`sec-fetch-mode`:       `cors`,
		`sec-fetch-site`:       `same-origin`,
		`user-agent`:           in.UserAgent,
		`x-context-properties`: in.ContextProperties,
		`x-debug-options`:      `bugReporterEnabled`,
		`x-discord-locale`:     `en-US`,
		`x-super-properties`:   in.SuperProperties,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return -1, err
	}

	if err != nil {
		return -1, err
	}

	return resp.StatusCode, nil
}

func (in *Instance) GetInvite() (int, error) {
	var Response ServerInfo

	req, err := http.NewRequest("GET", "https://discord.com/api/v9/invites/"+in.Invite+"?inputValue="+in.Invite+"&with_counts=true&with_expiration=true", nil)

	if err != nil {
		return -1, err
	}

	in.AddHeaders(false, map[string]string{
		`authority`:          `discord.com`,
		`accept`:             `*/*`,
		`accept-language`:    `en-US,en`,
		`authorization`:      in.Token,
		`content-type`:       `application/json`,
		`dnt`:                `1`,
		`referer`:            `https://discord.com/channels/@me`,
		`sec-ch-ua-mobile`:   `?0`,
		`sec-fetch-dest`:     `empty`,
		`sec-fetch-mode`:     `cors`,
		`sec-fetch-site`:     `same-origin`,
		`user-agent`:         in.UserAgent,
		`x-debug-options`:    `bugReporterEnabled`,
		`x-discord-locale`:   `en-US`,
		`x-super-properties`: in.SuperProperties,
	}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return -1, err
	}

	json.NewDecoder(resp.Body).Decode(&Response)

	in.GuildId = Response.Guild.ID
	in.ChannelId = Response.Channel.ID
	in.BuildBase64()

	return resp.StatusCode, nil
}

func (in *Instance) GetSession() error {
	req, err := http.NewRequest("GET", "https://discord.com/login", nil)

	if err != nil {
		return err
	}

	in.AddHeaders(true, map[string]string{}, req)

	resp, err := in.Client.Do(req)

	if err != nil {
		return err
	}

	if !Ok(resp.StatusCode) {
		return fmt.Errorf("could not get sesssion, status code: %v", resp.StatusCode)
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		return err
	}

	jsFile := regexp.MustCompile(`<script src="\/assets\/([a-zA-z0-9]+)\.js`).FindAll(bodyText, -1)
	jsFileParsed := strings.Split(string(jsFile[3]), "assets/")[1]
	in.BuildNumber, err = in.GetBuildNumber(jsFileParsed)
	in.BuildBase64()

	if err != nil {
		return err
	}

	return nil
}
