package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/rodolfodiazr/cars-cli/internal/car"
)

var (
	// ErrEmptyCarID indicates that an empty car ID was provided.
	ErrEmptyCarID = errors.New("empty car ID")
	// ErrCarNotFound indicates that the requested car could not be found.
	ErrCarNotFound = errors.New("car not found")
	// ErrCarMakeIsRequired indicates that the car make was not provided.
	ErrCarMakeIsRequired = errors.New("make is required")
	// ErrCarModelIsRequired indicates that the car model was not provided.
	ErrCarModelIsRequired = errors.New("model is required")
	// ErrCarColorIsRequired indicates that the car color was not provided.
	ErrCarColorIsRequired = errors.New("color is required")
	// ErrCarCategoryIsRequired indicates that the car category was not provided.
	ErrCarCategoryIsRequired = errors.New("category is required")
	// ErrCarInvalidYear indicates that the car year is invalid.
	ErrCarInvalidYear = errors.New("year is not valid")
	// ErrUnknown indicates that an error occurred whose cause could not be determined.
	ErrUnknown = errors.New("unknown error")
)

// Car defines the operations available for interacting with the Cars API.
type Car interface {
	ListCars(ctx context.Context, make, model string, year int) (car.Cars, error)
	GetCar(ctx context.Context, carID string) (car.Car, error)
	CreateCar(ctx context.Context, req car.CreateCar) (string, error)
	UpdateCar(ctx context.Context, carID string, req car.UpdateCar) error
	PartialUpdateCar(ctx context.Context, carID string, req car.UpdateCar) error
	DeleteCar(ctx context.Context, carID string) error
}

type carClient struct {
	basePath   string
	httpClient HttpClient
}

// NewCarClient creates a Car client that uses httpClient to send HTTP requests.
func NewCarClient(httpClient *http.Client, basePath string) Car {
	return &carClient{
		basePath:   basePath,
		httpClient: httpClient,
	}
}

// ListCars retrieves cars matching the specified filters.
func (c *carClient) ListCars(ctx context.Context, make, model string, year int) (car.Cars, error) {
	path := "/cars"

	// Set query params
	params := url.Values{}
	if make != "" {
		params.Add("make", make)
	}
	if model != "" {
		params.Add("model", model)
	}
	if year > 0 {
		params.Add("year", fmt.Sprintf("%d", year))
	}

	request, err := BuildRequest(http.MethodGet, c.basePath, path, params, nil)
	if err != nil {
		return car.Cars{}, err
	}
	request = request.WithContext(ctx)

	// Make the request
	var carsResponse CarsResponse
	if err := Do(c.httpClient, request, &carsResponse); err != nil {
		return nil, err
	}

	cars := car.Cars{}
	for _, c := range carsResponse {
		cars = append(cars, car.Car{
			ID:       c.CarID,
			Make:     c.Make,
			Model:    c.Model,
			Color:    c.Color,
			Category: c.Category,
			Year:     c.Year,
			Package:  c.Package,
			Mileage:  c.Mileage,
			Price:    c.Price,
		})
	}
	return cars, nil
}

// GetCar retrieves a car by its ID.
func (c *carClient) GetCar(ctx context.Context, carID string) (car.Car, error) {
	if carID == "" {
		return car.Car{}, ErrEmptyCarID
	}
	path := fmt.Sprintf("/cars/%s", carID)

	request, err := BuildRequest(http.MethodGet, c.basePath, path, nil, nil)
	if err != nil {
		return car.Car{}, err
	}
	request = request.WithContext(ctx)

	// Make the request
	var carResponse CarResponse
	if err := Do(c.httpClient, request, &carResponse); err != nil {
		var responseErr HttpResponseError
		if errors.As(err, &responseErr) {
			if responseErr.StatusCode == http.StatusNotFound {
				return car.Car{}, ErrCarNotFound
			}
		}
		return car.Car{}, err
	}

	return car.Car{
		ID:       carResponse.CarID,
		Make:     carResponse.Make,
		Model:    carResponse.Model,
		Color:    carResponse.Color,
		Category: carResponse.Category,
		Year:     carResponse.Year,
		Package:  carResponse.Package,
		Mileage:  carResponse.Mileage,
		Price:    carResponse.Price,
	}, nil
}

// CreateCar inserts a new car.
func (c *carClient) CreateCar(ctx context.Context, req car.CreateCar) (string, error) {
	path := "/cars"

	payload := CreateCarRequest{
		Make:     req.Make,
		Model:    req.Model,
		Color:    req.Color,
		Category: req.Category,
		Year:     req.Year,
		Package:  req.Package,
		Mileage:  req.Mileage,
		Price:    req.Price,
	}

	request, err := BuildRequest(http.MethodPost, c.basePath, path, nil, payload)
	if err != nil {
		return "", err
	}
	request = request.WithContext(ctx)

	// Make the request
	var response CarResponse
	if err := Do(c.httpClient, request, &response); err != nil {
		var responseErr HttpResponseError
		if errors.As(err, &responseErr) {
			if responseErr.StatusCode == http.StatusBadRequest {
				var validationErr CarValidationError
				if err := json.Unmarshal([]byte(responseErr.ResponseBody), &validationErr); err != nil {
					return "", err
				}
				return "", c.translateValidationError(validationErr)
			}
		}
		return "", err
	}
	return response.CarID, nil
}

// UpdateCar updates a car by its id.
func (c *carClient) UpdateCar(ctx context.Context, carID string, req car.UpdateCar) error {
	if carID == "" {
		return ErrEmptyCarID
	}
	path := fmt.Sprintf("/cars/%s", carID)

	payload := UpdateCarRequest{
		Make:     req.Make,
		Model:    req.Model,
		Color:    req.Color,
		Category: req.Category,
		Year:     req.Year,
		Package:  req.Package,
		Mileage:  req.Mileage,
		Price:    req.Price,
	}

	request, err := BuildRequest(http.MethodPut, c.basePath, path, nil, payload)
	if err != nil {
		return err
	}
	request = request.WithContext(ctx)

	// Make the request
	if err := Do(c.httpClient, request, nil); err != nil {
		var responseErr HttpResponseError
		if errors.As(err, &responseErr) {
			if responseErr.StatusCode == http.StatusBadRequest {
				var validationErr CarValidationError
				if err := json.Unmarshal([]byte(responseErr.ResponseBody), &validationErr); err != nil {
					return err
				}
				return c.translateValidationError(validationErr)
			}
		}
		return err
	}
	return nil
}

// PartialUpdateCar partially updates an existing car by its ID.
func (c *carClient) PartialUpdateCar(ctx context.Context, carID string, req car.UpdateCar) error {
	if carID == "" {
		return ErrEmptyCarID
	}
	path := fmt.Sprintf("/cars/%s", carID)

	payload := UpdateCarRequest{
		Make:     req.Make,
		Model:    req.Model,
		Color:    req.Color,
		Category: req.Category,
		Year:     req.Year,
		Package:  req.Package,
		Mileage:  req.Mileage,
		Price:    req.Price,
	}

	request, err := BuildRequest(http.MethodPatch, c.basePath, path, nil, payload)
	if err != nil {
		return err
	}
	request = request.WithContext(ctx)

	// Make the request
	if err := Do(c.httpClient, request, nil); err != nil {
		var responseErr HttpResponseError
		if errors.As(err, &responseErr) {
			if responseErr.StatusCode == http.StatusBadRequest {
				var validationErr CarValidationError
				if err := json.Unmarshal([]byte(responseErr.ResponseBody), &validationErr); err != nil {
					return err
				}
				return c.translateValidationError(validationErr)
			}
		}
		return err
	}
	return nil
}

// DeleteCar deletes a car by its id.
func (c *carClient) DeleteCar(ctx context.Context, carID string) error {
	if carID == "" {
		return ErrEmptyCarID
	}
	path := fmt.Sprintf("/cars/%s", carID)

	request, err := BuildRequest(http.MethodDelete, c.basePath, path, nil, nil)
	if err != nil {
		return err
	}
	request = request.WithContext(ctx)

	// Make the request
	if err := Do(c.httpClient, request, nil); err != nil {
		var responseErr HttpResponseError
		if errors.As(err, &responseErr) {
			if responseErr.StatusCode == http.StatusNotFound {
				return ErrCarNotFound
			}
		}
		return err
	}
	return nil
}

func (c *carClient) translateValidationError(validationErr CarValidationError) error {
	if validationErr.Details == "make is required" {
		return ErrCarMakeIsRequired
	}
	if validationErr.Details == "model is required" {
		return ErrCarModelIsRequired
	}
	if validationErr.Details == "color is required" {
		return ErrCarColorIsRequired
	}
	if validationErr.Details == "category is required" {
		return ErrCarCategoryIsRequired
	}
	if validationErr.Details == "year is not valid" {
		return ErrCarInvalidYear
	}
	return ErrUnknown
}
