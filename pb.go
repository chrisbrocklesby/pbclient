package pbclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type PB struct {
	BaseURL    string
	Token      string
	Collection string
	Identity   string
	Password   string
	Client     *http.Client
}

func New(url string) *PB {
	return &PB{
		BaseURL: url,
		Client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (pb *PB) Login(collection, identity, password string) error {
	var path string
	if collection == "_superuser" {
		path = "/api/admins/auth-with-password"
	} else {
		path = "/api/collections/" + collection + "/auth-with-password"
	}

	body, err := json.Marshal(map[string]string{
		"identity": identity,
		"password": password,
	})
	if err != nil {
		return err
	}

	res, err := pb.Client.Post(pb.BaseURL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("login failed: %s", string(b))
	}

	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return err
	}

	token, _ := out["token"].(string)
	if token == "" {
		return fmt.Errorf("login failed: missing token")
	}

	pb.Token = token
	pb.Collection = collection
	pb.Identity = identity
	pb.Password = password

	return nil
}

func (pb *PB) refreshAuth() error {
	var path string
	if pb.Collection == "_superuser" {
		path = "/api/admins/auth-refresh"
	} else {
		path = "/api/collections/" + pb.Collection + "/auth-refresh"
	}

	req, err := http.NewRequest(http.MethodPost, pb.BaseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", pb.Token)

	res, err := pb.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("refresh failed: %s", string(b))
	}

	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return err
	}

	token, _ := out["token"].(string)
	if token == "" {
		return fmt.Errorf("refresh failed: missing token")
	}

	pb.Token = token
	return nil
}

func (pb *PB) ensureAuth() error {
	if pb.Collection == "" || pb.Identity == "" || pb.Password == "" {
		return fmt.Errorf("not authenticated")
	}

	if pb.Token == "" {
		return pb.Login(pb.Collection, pb.Identity, pb.Password)
	}

	if err := pb.refreshAuth(); err == nil {
		return nil
	}

	return pb.Login(pb.Collection, pb.Identity, pb.Password)
}

func hasFile(m map[string]any) bool {
	for _, v := range m {
		if _, ok := v.(*os.File); ok {
			return true
		}
	}
	return false
}

func buildBody(payload map[string]any) ([]byte, string, error) {
	if payload == nil {
		return nil, "", nil
	}

	if hasFile(payload) {
		var buf bytes.Buffer
		writer := multipart.NewWriter(&buf)

		for key, val := range payload {
			switch v := val.(type) {
			case *os.File:
				if v == nil {
					continue
				}

				if _, err := v.Seek(0, 0); err != nil {
					return nil, "", err
				}

				part, err := writer.CreateFormFile(key, filepath.Base(v.Name()))
				if err != nil {
					return nil, "", err
				}

				if _, err := io.Copy(part, v); err != nil {
					return nil, "", err
				}

			default:
				if err := writer.WriteField(key, fmt.Sprint(v)); err != nil {
					return nil, "", err
				}
			}
		}

		if err := writer.Close(); err != nil {
			return nil, "", err
		}

		return buf.Bytes(), writer.FormDataContentType(), nil
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, "", err
	}

	return body, "application/json", nil
}

func (pb *PB) send(method, path, contentType string, body []byte) (*http.Response, error) {
	req, err := http.NewRequest(method, pb.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	if pb.Token != "" {
		req.Header.Set("Authorization", pb.Token)
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	return pb.Client.Do(req)
}

func (pb *PB) Do(method, path string, payload map[string]any) (map[string]any, error) {
	body, contentType, err := buildBody(payload)
	if err != nil {
		return nil, err
	}

	if pb.Token == "" {
		if err := pb.ensureAuth(); err != nil {
			return nil, err
		}
	}

	res, err := pb.send(method, path, contentType, body)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode == http.StatusUnauthorized {
		res.Body.Close()

		if err := pb.ensureAuth(); err != nil {
			return nil, err
		}

		res, err = pb.send(method, path, contentType, body)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
	}

	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("%s %s failed: %s", method, path, string(b))
	}

	var out map[string]any
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		return nil, err
	}

	return out, nil
}

func (pb *PB) Get(path string) (map[string]any, error) {
	return pb.Do(http.MethodGet, path, nil)
}

func (pb *PB) Post(path string, payload map[string]any) (map[string]any, error) {
	return pb.Do(http.MethodPost, path, payload)
}

func (pb *PB) Patch(path string, payload map[string]any) (map[string]any, error) {
	return pb.Do(http.MethodPatch, path, payload)
}

func (pb *PB) Put(path string, payload map[string]any) (map[string]any, error) {
	return pb.Do(http.MethodPut, path, payload)
}

func (pb *PB) Delete(path string) (map[string]any, error) {
	return pb.Do(http.MethodDelete, path, nil)
}

func Item(res map[string]any) map[string]any {
	return res
}

func Items(res map[string]any) []map[string]any {
	raw, ok := res["items"].([]any)
	if !ok {
		return nil
	}

	out := make([]map[string]any, 0, len(raw))
	for _, v := range raw {
		if m, ok := v.(map[string]any); ok {
			out = append(out, m)
		}
	}
	return out
}

func Query(path string, q url.Values) string {
	if len(q) == 0 {
		return path
	}
	return path + "?" + q.Encode()
}
