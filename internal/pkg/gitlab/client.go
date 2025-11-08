package gitlab

import (
    "bufio"
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "net/url"
    "strconv"
)

var GitLabToken string // Токен для авторизации

type Pipeline struct {
    ID     int    `json:"id"`
    Status string `json:"status"`
    Ref    string `json:"ref"`
    WebURL string `json:"web_url"`
}

func GetPublicPipelines(projectID int, limit int, branch string, status string) ([]Pipeline, error) {
    baseURL := fmt.Sprintf("https://gitlab.com/api/v4/projects/%d/pipelines", projectID)

    params := url.Values{}
    params.Add("per_page", strconv.Itoa(limit))
    if branch != "" {
        params.Add("ref", branch)
    }
    if status != "" {
        params.Add("status", status)
    }

    fullURL := baseURL + "?" + params.Encode()
    req, err := http.NewRequest("GET", fullURL, nil)
    if err != nil {
        return nil, err
    }
    if GitLabToken != "" {
        req.Header.Set("Authorization", "Bearer "+GitLabToken)
    }
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    var pipelines []Pipeline
    if err := json.NewDecoder(resp.Body).Decode(&pipelines); err != nil {
        return nil, err
    }
    return pipelines, nil
}

func GetJobLogs(projectID int, jobID int) (string, error) {
    url := fmt.Sprintf("https://gitlab.com/api/v4/projects/%d/jobs/%d/trace", projectID, jobID)
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return "", err
    }
    if GitLabToken != "" {
        req.Header.Set("Authorization", "Bearer "+GitLabToken)
    }
    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    scanner := bufio.NewScanner(resp.Body)
    var logs string
    for scanner.Scan() {
        logs += scanner.Text() + "\n"
    }
    if err := scanner.Err(); err != nil {
        return "", err
    }
    return logs, nil
}

func TriggerPipeline(projectID int, ref string, variables map[string]string, token string) error {
    url := fmt.Sprintf("https://gitlab.com/api/v4/projects/%d/pipeline", projectID)

    data := map[string]interface{}{
        "ref":       ref,
        "variables": []map[string]string{},
    }
    for key, value := range variables {
        data["variables"] = append(data["variables"].([]map[string]string), map[string]string{
            "key":   key,
            "value": value,
        })
    }

    jsonData, err := json.Marshal(data)
    if err != nil {
        return err
    }

    req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
    if err != nil {
        return err
    }

    req.Header.Set("Content-Type", "application/json")
    if token != "" {
        req.Header.Set("Authorization", "Bearer "+token)
    } else if GitLabToken != "" {
        req.Header.Set("Authorization", "Bearer "+GitLabToken)
    }

    client := &http.Client{}
    resp, err := client.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
        return fmt.Errorf("failed to trigger pipeline: %s", resp.Status)
    }

    return nil
}
