package capsolver

import (
	utils "DiscordJoiner/Core/Utils"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"
)

func NewSolver(apiKey, userAgent, siteKey, url, rqdata string) *Instance {
	return &Instance{
		Client: &http.Client{
			Timeout: 60 * time.Second,
		},
		ApiKey:    apiKey,
		UserAgent: userAgent,
		SiteKey:   siteKey,
		Url:       url,
		RqData:    rqdata,
	}
}

func (in *Instance) CapsolverSolve() string {
	jsonStr := []byte(`{"clientKey": "` + in.ApiKey + `","task": {"AppID": "94181BCE-D278-4DFE-91E9-5F59BE81101E", "type": "HCaptchaTaskProxyless","websiteURL": "` + in.Url + `","websiteKey": "` + in.SiteKey + `","enterprisePayload": {"rqdata": "` + in.RqData + `"},"userAgent": "` + in.UserAgent + `"}}`)

	req, err := http.NewRequest("POST", "https://api.capsolver.com/createTask", bytes.NewBuffer(jsonStr))

	if err != nil {
		utils.LogError("%s", err.Error())
		return ""
	}

	req.Header.Add("Content-Type", "application/json")

	resp, err := in.Client.Do(req)

	if err != nil {
		utils.LogError("%s", err.Error())
		return ""
	}

	defer resp.Body.Close()
	bodyText, err := io.ReadAll(resp.Body)

	if err != nil {
		utils.LogError("%s", err.Error())
		return ""
	}

	var Response CapSolverCreateTaskResponse

	err = json.Unmarshal(bodyText, &Response)

	if err != nil {
		utils.LogError("%s", err.Error())
		return ""
	}

	if Response.ErrorID != 0 {
		utils.LogError("Could not create task, Error Code: %v", Response.ErrorCode)
		return ""
	}

	Payload2 := CapSolverGetResPayload{
		ClientKey: in.ApiKey,
		TaskID:    Response.TaskID,
	}

	marshalled, err := json.Marshal(Payload2)

	if err != nil {
		utils.LogError("%s", err.Error())
		return ""
	}

	for i := 0; i < 60; i++ {
		req, err = http.NewRequest("POST", "https://api.capsolver.com/getTaskResult", bytes.NewBuffer(marshalled))

		if err != nil {
			utils.LogError("%s", err.Error())
			return ""
		}

		req.Header.Add("Content-Type", "application/json")

		resp, err = in.Client.Do(req)

		if err != nil {
			utils.LogError("%s", err.Error())
			return ""
		}

		defer resp.Body.Close()
		bodyText1, err := io.ReadAll(resp.Body)

		if err != nil {
			utils.LogError("%s", err.Error())
			return ""
		}

		var GetResponse CapSolverGetRes

		err = json.Unmarshal(bodyText1, &GetResponse)

		if err != nil {
			utils.LogError("%s", err.Error())
			return ""
		}

		if GetResponse.Status != "ready" && GetResponse.Status != "processing" {
			utils.LogError("Could not solve captcha, Error ID: %v", GetResponse.ErrorID)
			return ""
		} else if GetResponse.Status == "ready" {
			return GetResponse.Solution.Token
		} else {
			time.Sleep(time.Second * 2)
			continue
		}
	}

	return ""
}
