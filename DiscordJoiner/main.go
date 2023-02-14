package main

import (
	auth "DiscordJoiner/Core/Auth"
	captcha "DiscordJoiner/Core/CapSolver"
	client "DiscordJoiner/Core/Client"
	joiner "DiscordJoiner/Core/Joiner"
	utils "DiscordJoiner/Core/Utils"
	"math/rand"
	"strconv"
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
	Invite, Delay                                       string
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
	var (
		OS       string
		SechChUa string
	)
	_, details, tlsClient, err := client.NewTlsClient("", true, 60)

	if err != nil {
		utils.LogError("%v", err)
		return
	}

	userAgent := details["UserAgent"].(string)

	if strings.Contains(userAgent, "Chrome/") {
		SechChUa = strings.Split(strings.Split(userAgent, "Chrome/")[1], ".")[0]
	}

	if client.NotBlacklistedOS(userAgent) {
		if strings.Contains(userAgent, "Macintosh") {
			OS = "macOS"
		} else if strings.Contains(userAgent, "Windows") {
			OS = "Windows"
		}
	}

	if strings.Contains(token, ":") {
		token = strings.Split(token, ":")[2]
	}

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

	Delay = utils.LogInput("%v", "What is your delay (Example: 10-50)")

	BaseDelay, LimitDelay := strings.Split(Delay, "-")[0], strings.Split(Delay, "-")[1]

	NBaseDelay, _ := strconv.Atoi(BaseDelay)
	NLimitDelay, _ := strconv.Atoi(LimitDelay)

	utils.Clear()

	for _, v := range Tokens {
		rand.Seed(time.Now().UTC().UnixNano())

		var Proxy string

		if !Config.Proxyless {
			Proxy = Proxies.Next()
		} else {
			Proxy = ""
		}

		createThread(Proxy, v, Invite)

		time.Sleep(time.Duration(rand.Intn(NLimitDelay)+NBaseDelay) * time.Second)
	}
}
