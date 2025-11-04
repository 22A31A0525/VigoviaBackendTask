package models

import "time"

type Itinerary struct {
	ID         string              `json:"id"`
	UserID     string              `json:"user_id"`
	Title      string              `json:"title"`
	StartDate  time.Time           `json:"start_date"`
	EndDate    time.Time           `json:"end_date"`
	Hotels     map[string]Hotel    `json:"hotels"`
	Flights    map[string]Flight   `json:"flights"`
	Activities map[string]Activity `json:"activities"`
	Transfers  map[string]Transfer `json:"transfers"`
	Payments   map[string]Payment  `json:"payments"`
	Inclusions []string            `json:"inclusions"`
	Exclusions []string            `json:"exclusions"`
	CreatedAt  time.Time           `json:"created_at"`
	UpdatedAt  time.Time           `json:"updated_at"`
}

type CreateItinerary struct {
	Title      string          `json:"title"`
	StartDate  time.Time       `json:"start_date"`
	EndDate    time.Time       `json:"end_date"`
	Hotels     []HotelInput    `json:"hotels"`
	Flights    []FlightInput   `json:"flights"`
	Activities []ActivityInput `json:"activities"`
	Transfers  []TransferInput `json:"transfers"`
	Payments   []PaymentInput  `json:"payments"`
	Inclusions []string        `json:"inclusions"`
	Exclusions []string        `json:"exclusions"`
}

type Hotel struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	City     string    `json:"city"`
	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`
	Nights   int       `json:"nights"`
}

type HotelInput struct {
	Name     string    `json:"name"`
	City     string    `json:"city"`
	CheckIn  time.Time `json:"check_in"`
	CheckOut time.Time `json:"check_out"`
	Nights   int       `json:"nights"`
}

type Flight struct {
	ID        string    `json:"id"`
	Airline   string    `json:"airline"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	FlightNo  string    `json:"flight_no"`
	Departure time.Time `json:"departure"`
	Arrival   time.Time `json:"arrival"`
}

type FlightInput struct {
	Airline   string    `json:"airline"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	FlightNo  string    `json:"flight_no"`
	Departure time.Time `json:"departure"`
	Arrival   time.Time `json:"arrival"`
}

type Activity struct {
	ID        string `json:"id"`
	Day       int    `json:"day"`
	TimeOfDay string `json:"time_of_day"` // morning, afternoon, evening
	Title     string `json:"title"`
	Location  string `json:"location"`
}

type ActivityInput struct {
	Day       int    `json:"day"`
	TimeOfDay string `json:"time_of_day"`
	Title     string `json:"title"`
	Location  string `json:"location"`
}

type Transfer struct {
	ID     string    `json:"id"`
	Pickup string    `json:"pickup"`
	Drop   string    `json:"drop"`
	Mode   string    `json:"mode"` // e.g., cab, bus, train
	Timing time.Time `json:"timing"`
}

type TransferInput struct {
	Pickup string    `json:"pickup"`
	Drop   string    `json:"drop"`
	Mode   string    `json:"mode"`
	Timing time.Time `json:"timing"`
}

type Payment struct {
	ID      string    `json:"id"`
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
	Status  string    `json:"status"` // "pending", "paid", etc.
}

type PaymentInput struct {
	Amount  float64   `json:"amount"`
	DueDate time.Time `json:"due_date"`
	Status  string    `json:"status"`
}
