package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/adhikag24/go-resumable-upload/utils/hash"
)

func main() {
	file, err := os.Open("assets/capybara.jpg")
	if err != nil {
		slog.Error("failed to open the file", slog.String("error", err.Error()))
		panic("failed to open the file")
	}

	defer file.Close()

	request, err := http.NewRequest(http.MethodPost, "http://localhost:8080/api/v1/binary", file)
	if err != nil {
		slog.Error("failed to create request", slog.String("error", err.Error()))
		return
	}

	hasVal, err := hash.GetHashValFromFile(file)
	if err != nil {
		slog.Error("failed to create hash from file", slog.String("error", err.Error()))
		return
	}

	request.Header.Set("X-Checksum", hasVal)

	httpClient := &http.Client{}
	resp, err := httpClient.Do(request)
	if err != nil {
		slog.Error("failed to send the request", slog.String("error", err.Error()))
		return
	}

	defer resp.Body.Close()

	slog.Debug("check upload response", slog.Int("status", resp.StatusCode))
}
