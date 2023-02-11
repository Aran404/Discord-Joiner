package main

import (
	auth "DiscordJoiner/Core/Auth"
	captcha "DiscordJoiner/Core/CapSolver"
	joiner "DiscordJoiner/Core/Joiner"
	client "DiscordJoiner/Core/TlsClient"
	utils "DiscordJoiner/Core/Utils"
	"strings"
	"sync"
	"time"
)

var (
	Joins, Locked, Invalid, ProxyError, Captchas, Fails int
	Config                                              joiner.Config
	name                                                string = "Joiner"
	ownerid                                             string = "LCDmGSlZxE"
	version                                             string = "1.0"
	Tokens                                              []string
	Proxies                                             *utils.Iterator
	Wg                                                  sync.WaitGroup
	Invite                                              string
)

func init() {
	utils.Clear()

	Config = utils.LoadConfig("./config.json")

	auth.Api(name, ownerid, version)
	auth.Init()
	auth.License(Config.License)

	Tokens = utils.Readlines("Data/tokens.txt")

	if !Config.Proxyless {
		Proxies = utils.NewFromFile("Data/proxies.txt")
	}

	Config.Fingerprinting.ChromeVersion = strings.Split(Config.Fingerprinting.ChromeVersion, ".")[0]
}

func createThread(proxy, token, invite string) {
	tlsClient, err := client.NewClient(client.Browser{JA3: "771,4865-4866-4867-49195-49199-49196-49200-52393-52392-49171-49172-156-157-47-53,0-23-65281-10-11-35-16-5-13-18-51-45-43-27-17513-21,29-23-24,0", UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36", Cookies: nil}, 60, false, "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36", "http://0P1Mk9Xfm-cc-ca-sid-94493709:X8dU4t3Lb@gw.proxy.rainproxy.io:5959")

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

	userAgent := "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/108.0.0.0 Safari/537.36"
	SechChUa := "108"
	OS := "MacOS"

	in := joiner.Instance{
		UserAgent: userAgent,
		SechChUa:  SechChUa,
		OS:        OS,
		Client:    tlsClient,
		Token:     token,
		Invite:    invite,
	}

	err = in.GetSession()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	statusCode, err := in.GetInvite()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	switch statusCode {
	case 403:
		utils.LogError("Locked Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		Locked++
		return
	case 401:
		utils.LogError("Invalid Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		Invalid++
		return
	case 429:
		utils.LogError("Rate Limited Token: %v", in.Token)
		ProxyError++
		return
	}

	statusCode, err = in.JoinServer()

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	switch statusCode {
	case 405:
		utils.LogInfo("Captcha On Join: %v", in.Token)
		Captchas++
		Solver := captcha.NewSolver(Config.APIKey, in.UserAgent, in.SiteKey, in.Url, in.RqData)

		if err != nil {
			utils.LogError("%v", err)
			return
		}

		solution := Solver.CapsolverSolve()

		if solution == "" {
			return
		}

		status, err := in.SubmitCaptcha(solution)

		if err != nil {
			utils.LogError("%v", err)
			return
		}

		if status == 200 {
			utils.LogSuccess("Joined Server: %v", in.Token)
			Joins++
			return
		} else {
			utils.LogError("Could Not Join, Token: %v", in.Token)
			Fails++
			return
		}

	case 403:
		utils.LogError("Locked Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		Locked++
	case 401:
		utils.LogError("Invalid Token: %v", in.Token)
		utils.DeleteLine("Data/tokens.txt", in.Token)
		Invalid++
	case 429:
		utils.LogError("Rate Limited Token: %v", in.Token)
		ProxyError++
	case 200, 201, 204:
		utils.LogSuccess("Joined Server: %v", in.Token)
		Joins++
	}
}

func main() {
	go func() {
		for {
			time.Sleep(10 * time.Millisecond)
			utils.Title("Aran ^| Joins: %d ^| Locked: %d ^| Invalid: %d ^| ProxyErrors: %d ^| Captchas: %d ^| Fails: %d")
		}
	}()

	Invite = utils.LogInput("%v", "What server do you want to join")

	if strings.Contains(Invite, ".gg/") {
		Invite = strings.Split(Invite, ".gg/")[1]
	} else if strings.Contains(Invite, "invite/") {
		Invite = strings.Split(Invite, "invite/")[1]
	}

	utils.Clear()

	guard := make(chan struct{}, Config.Threads)

	for _, v := range Tokens {
		guard <- struct{}{}
		Wg.Add(1)

		var Proxy string

		if !Config.Proxyless {
			Proxy = Proxies.Next()
		} else {
			Proxy = ""
		}

		go func(token string) {
			createThread(Proxy, token, Invite)
			Wg.Done()
			<-guard
		}(v)
	}

	Wg.Wait()
}
