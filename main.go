package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/joho/godotenv"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func uploadFile(url, token, filePath string, client *http.Client, id int) error {
	// Open file
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("goroutine %d: failed to open file: %w", id, err)
	}
	defer file.Close()

	// Prepare multipart body
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filePath)
	if err != nil {
		return fmt.Errorf("goroutine %d: failed to create form file: %w", id, err)
	}

	_, err = io.Copy(part, file)
	if err != nil {
		return fmt.Errorf("goroutine %d: failed to copy file: %w", id, err)
	}

	err = writer.Close()
	if err != nil {
		return fmt.Errorf("goroutine %d: failed to close writer: %w", id, err)
	}

	// Create request
	req, err := http.NewRequest("POST", url, &body)
	if err != nil {
		return fmt.Errorf("goroutine %d: failed to create request: %w", id, err)
	}

	req.Header.Set("Authorization", token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// Do request
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("goroutine %d: request failed: %w", id, err)
	}
	defer resp.Body.Close()

	// Read response
	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("goroutine %d: status=%d, response=%s\n", id, resp.StatusCode, string(respBody))
	return nil
}

func verifyMe(url, email, password string) (string, error) {

	payload := loginRequest{Email: email, Password: password}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("failed to marshal login request: %w", err)
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(data))
	if err != nil {
		return "", fmt.Errorf("failed to create login request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("login request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("login failed: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var res loginResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", fmt.Errorf("failed to decode login response: %w", err)
	}

	if res.AccessToken == "" {
		return "", fmt.Errorf("login response missing token")
	}

	return res.AccessToken, nil
}

func main() {
	
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Warning: .env file not found, using system environment variables")
	}

	uploadUrl := os.Getenv("UPLOAD_URL")
	loginUrl := os.Getenv("LOGIN_URL")
	email := os.Getenv("EMAIL_ADDRESS")
	pass := os.Getenv("EMAIL_PASSWORD")
	uploadIteration := os.Getenv("UPLOAD_ITERATION")
	uploadIterationInt, err := strconv.Atoi(uploadIteration)
	if err != nil {
		fmt.Println("Error converting string to int:", err)
	}

	if uploadUrl == "" || email == "" || pass == "" || loginUrl == "" {
		fmt.Println("Missing required environment variables (UPLOAD_URL, EMAIL_ADDRESS, EMAIL_PASSWORD, LOGIN_URL)")
		return
	}

	// Verify and get token
	token, err := verifyMe(loginUrl, email, pass)
	if err != nil {
		fmt.Printf("something bad happened during verifying you: %+v\n", err)
		return
	}

	filePath := "free-diet-plan-fitoland-download-1220K.pdf"

	client := &http.Client{}

	var numRequests = uploadIterationInt
	var wg sync.WaitGroup
	wg.Add(numRequests)

	for i := 0; i < numRequests; i++ {
		go func(id int) {
			defer wg.Done()
			if err := uploadFile(uploadUrl, token, filePath, client, id); err != nil {
				fmt.Println("Error:", err)
			}
		}(i)
	}

	wg.Wait()
	fmt.Println("All uploads finished.")
}
