package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"Vigovia-Itinerary/internal/models"
	"Vigovia-Itinerary/internal/storage"

	"github.com/google/uuid"
	"github.com/jung-kurt/gofpdf"
)

func drawTableRow(pdf *gofpdf.Fpdf, texts []string, widths []float64, lineHeight float64, isHeader bool) {
	// Set styles for header
	if isHeader {
		pdf.SetFont("arialunicode", "B", 11)
		pdf.SetFillColor(240, 248, 255) // A light blue for headers
	} else {
		pdf.SetFont("arialunicode", "", 11)
		pdf.SetFillColor(255, 255, 255) // White for data rows
	}

	// Calculate the maximum number of lines needed for this row
	maxLines := 1
	for i, txt := range texts {
		lines := pdf.SplitLines([]byte(txt), widths[i]-2) // -2 for cell padding
		if len(lines) > maxLines {
			maxLines = len(lines)
		}
	}
	rowHeight := float64(maxLines) * lineHeight

	// Check if we need a new page before drawing
	if pdf.GetY()+rowHeight > 280 { // 280 is a safe margin before footer
		pdf.AddPage()
	}

	startX := pdf.GetX()
	currentY := pdf.GetY()

	// Draw the cells
	for i, txt := range texts {
		// Draw the cell background and border
		pdf.Rect(startX, currentY, widths[i], rowHeight, "FD")
		// Set the text position (with padding)
		pdf.SetXY(startX+1, currentY+1)
		// Add the text with MultiCell for word wrapping
		pdf.MultiCell(widths[i]-2, lineHeight, txt, "", "L", false)
		// Move to the next cell's start position
		startX += widths[i]
	}

	// Move the Y cursor to the bottom of the drawn row
	pdf.SetY(currentY + rowHeight)
}

func CreateItinerary(req models.CreateItinerary, userID string) models.Itinerary {
	log.Printf("Creating itinerary for userID=%s, title=%s", userID, req.Title)
	it := models.Itinerary{
		ID:         uuid.NewString(),
		UserID:     userID,
		Title:      req.Title,
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
		Hotels:     make(map[string]models.Hotel),
		Flights:    make(map[string]models.Flight),
		Activities: make(map[string]models.Activity),
		Transfers:  make(map[string]models.Transfer),
		Payments:   make(map[string]models.Payment),
		Inclusions: req.Inclusions,
		Exclusions: req.Exclusions,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	for _, h := range req.Hotels {
		hid := uuid.NewString()
		it.Hotels[hid] = models.Hotel{
			ID:       hid,
			Name:     h.Name,
			City:     h.City,
			CheckIn:  h.CheckIn,
			CheckOut: h.CheckOut,
			Nights:   h.Nights,
		}
	}

	for _, f := range req.Flights {
		fid := uuid.NewString()
		it.Flights[fid] = models.Flight{
			ID:        fid,
			Airline:   f.Airline,
			From:      f.From,
			To:        f.To,
			FlightNo:  f.FlightNo,
			Departure: f.Departure,
			Arrival:   f.Arrival,
		}
	}

	for _, a := range req.Activities {
		aid := uuid.NewString()
		it.Activities[aid] = models.Activity{
			ID:        aid,
			Day:       a.Day,
			TimeOfDay: a.TimeOfDay,
			Title:     a.Title,
			Location:  a.Location,
		}
	}

	for _, t := range req.Transfers {
		tid := uuid.NewString()
		it.Transfers[tid] = models.Transfer{
			ID:     tid,
			Pickup: t.Pickup,
			Drop:   t.Drop,
			Mode:   t.Mode,
			Timing: t.Timing,
		}
	}

	for _, p := range req.Payments {
		pid := uuid.NewString()
		it.Payments[pid] = models.Payment{
			ID:      pid,
			Amount:  p.Amount,
			DueDate: p.DueDate,
			Status:  p.Status,
		}
	}

	storage.SaveItinerary(it)
	log.Printf("Itinerary created successfully: userID=%s, itineraryID=%s", userID, it.ID)

	return it
}

func UpdateItinerary(existing models.Itinerary, req models.CreateItinerary) models.Itinerary {
	log.Printf("Updating itinerary: itineraryID=%s, userID=%s", existing.ID, existing.UserID)
	existing.Title = req.Title
	existing.StartDate = req.StartDate
	existing.EndDate = req.EndDate
	existing.UpdatedAt = time.Now()
	existing.Inclusions = req.Inclusions
	existing.Exclusions = req.Exclusions

	// Reset hotels map and reassign IDs
	existing.Hotels = make(map[string]models.Hotel)
	for _, h := range req.Hotels {
		hid := uuid.NewString()
		existing.Hotels[hid] = models.Hotel{
			ID:       hid,
			Name:     h.Name,
			City:     h.City,
			CheckIn:  h.CheckIn,
			CheckOut: h.CheckOut,
			Nights:   h.Nights,
		}
	}

	// Reset flights map and reassign IDs
	existing.Flights = make(map[string]models.Flight)
	for _, f := range req.Flights {
		fid := uuid.NewString()
		existing.Flights[fid] = models.Flight{
			ID:        fid,
			Airline:   f.Airline,
			From:      f.From,
			To:        f.To,
			FlightNo:  f.FlightNo,
			Departure: f.Departure,
			Arrival:   f.Arrival,
		}
	}

	// Reset activities map and reassign IDs
	existing.Activities = make(map[string]models.Activity)
	for _, a := range req.Activities {
		aid := uuid.NewString()
		existing.Activities[aid] = models.Activity{
			ID:        aid,
			Day:       a.Day,
			TimeOfDay: a.TimeOfDay,
			Title:     a.Title,
			Location:  a.Location,
		}
	}

	existing.Transfers = make(map[string]models.Transfer)
	for _, t := range req.Transfers {
		tid := uuid.NewString()
		existing.Transfers[tid] = models.Transfer{
			ID:     tid,
			Pickup: t.Pickup,
			Drop:   t.Drop,
			Mode:   t.Mode,
			Timing: t.Timing,
		}
	}

	existing.Payments = make(map[string]models.Payment)
	for _, t := range req.Payments {
		tid := uuid.NewString()
		existing.Payments[tid] = models.Payment{
			ID:      tid,
			Amount:  t.Amount,
			DueDate: t.DueDate,
			Status:  t.Status,
		}
	}
	log.Printf("Itinerary updated successfully: itineraryID=%s", existing.ID)
	return existing
}

func GetAllItinerariesByUser(userID string) []models.Itinerary {
	return storage.GetAllItineraries(userID)
}

func GenerateItineraryPDF(it models.Itinerary) (string, error) {

	log.Printf("Generating professional PDF for itineraryID=%s, userID=%s", it.ID, it.UserID)

	outputDir := "output"

	os.MkdirAll(outputDir, os.ModePerm)

	filename := fmt.Sprintf("itinerary_%s.pdf", it.ID)

	filepath := filepath.Join(outputDir, filename)

	pdf := gofpdf.New("P", "mm", "A4", "")

	pdf.AddUTF8Font("arialunicode", "", "C:\\Users\\teja9\\OneDrive\\Desktop\\go\\Vigovia-Itinerary\\arial-unicode-ms.ttf")

	pdf.AddUTF8Font("arialunicode", "B", "C:\\Users\\teja9\\OneDrive\\Desktop\\go\\Vigovia-Itinerary\\arial-unicode-ms.ttf")

	pdf.AddUTF8Font("arialunicode", "I", "C:\\Users\\teja9\\OneDrive\\Desktop\\go\\Vigovia-Itinerary\\arial-unicode-ms.ttf")

	pdf.SetFont("arialunicode", "", 14)

	pdf.SetMargins(15, 15, 15)

	pdf.AddPage()

	// ─── HEADER ─────────────────────────────────────────────

	pdf.SetFillColor(34, 102, 141) // teal-blue

	pdf.SetTextColor(255, 255, 255)

	pdf.CellFormat(0, 14, "Travel Itinerary", "1", 1, "C", true, 0, "")

	pdf.Ln(8)

	pdf.SetTextColor(0, 0, 0)

	pdf.SetFont("arialunicode", "", 12)

	pdf.MultiCell(0, 8, fmt.Sprintf(

		"Title: %s\nUser ID: %s\n Id: %s\nTrip Duration: %s → %s",

		it.Title,

		it.UserID,

		it.ID,

		it.StartDate.Format("02 Jan 2006"),

		it.EndDate.Format("02 Jan 2006"),
	), "", "L", false)

	pdf.Ln(5)

	// ─── FUNCTION TO DRAW SECTION HEADER ────────────────────

	drawSection := func(title string) {

		pdf.SetFillColor(230, 230, 230)

		pdf.SetFont("arialunicode", "", 13)

		pdf.CellFormat(0, 10, title, "", 1, "L", true, 0, "")

		pdf.Ln(2)

		pdf.SetFont("arialunicode", "", 12)

	}

	// ─── HOTELS TABLE ───────────────────────────────────────

	drawSection("Hotels")

	if len(it.Hotels) == 0 {

		pdf.Cell(0, 8, "No hotels added.")

		pdf.Ln(6)

	} else {

		widths := []float64{50, 35, 35, 35, 25}

		drawTableRow(pdf, []string{"Name", "City", "Check-in", "Check-out", "Nights"}, widths, 8, true)

		for _, h := range it.Hotels {

			drawTableRow(pdf, []string{h.Name, h.City, h.CheckIn.Format("02 Jan"), h.CheckOut.Format("02 Jan"), fmt.Sprintf("%d", h.Nights)}, widths, 8, false)

		}

	}

	pdf.Ln(5)

	// ─── FLIGHTS ────────────────────────────────────────────

	drawSection("Flights")

	if len(it.Flights) == 0 {

		pdf.Cell(0, 8, "No flights added.")

		pdf.Ln(6)

	} else {

		widths := []float64{30, 25, 25, 30, 40, 40}

		drawTableRow(pdf, []string{"Airline", "From", "To", "Flight No", "Departure", "Arrival"}, widths, 8, true)

		for _, f := range it.Flights {

			drawTableRow(pdf, []string{f.Airline, f.From, f.To, f.FlightNo, f.Departure.Format("02 Jan 2006 15:04"), f.Arrival.Format("02 Jan 2006 15:04")}, widths, 8, false)

		}

	}

	pdf.Ln(5)

	// ─── ACTIVITIES ─────────────────────────────────────────

	drawSection("Activities")

	if len(it.Activities) == 0 {

		pdf.Cell(0, 8, "No activities added.")

		pdf.Ln(6)

	} else {

		widths := []float64{20, 30, 60, 70}

		drawTableRow(pdf, []string{"Day", "Time of Day", "Title", "Location"}, widths, 8, true)

		for _, a := range it.Activities {

			drawTableRow(pdf, []string{fmt.Sprintf("%d", a.Day), a.TimeOfDay, a.Title, a.Location}, widths, 8, false)

		}

	}

	pdf.Ln(5)

	// ─── TRANSFERS ──────────────────────────────────────────

	drawSection("Transfers")

	if len(it.Transfers) == 0 {

		pdf.Cell(0, 8, "No transfers added.")

		pdf.Ln(6)

	} else {

		widths := []float64{40, 40, 30, 70}

		drawTableRow(pdf, []string{"Pickup", "Drop", "Mode", "Timing"}, widths, 8, true)

		for _, t := range it.Transfers {

			drawTableRow(pdf, []string{t.Pickup, t.Drop, t.Mode, t.Timing.Format("02 Jan 2006 15:04")}, widths, 8, false)

		}

	}

	pdf.Ln(5)

	// ─── PAYMENTS TABLE ─────────────────────────────────────

	drawSection("Payment Plan")

	if len(it.Payments) == 0 {

		pdf.Cell(0, 8, "No payment plans.")

		pdf.Ln(6)

	} else {

		widths := []float64{60, 60, 60}

		drawTableRow(pdf, []string{"Amount", "Due Date", "Status"}, widths, 8, true)

		for _, p := range it.Payments {

			drawTableRow(pdf, []string{fmt.Sprintf("%.2f", p.Amount), p.DueDate.Format("02 Jan 2006"), p.Status}, widths, 8, false)

		}

	}

	pdf.Ln(5)

	// ─── INCLUSIONS & EXCLUSIONS ────────────────────────────

	drawSection("Inclusions")

	if len(it.Inclusions) == 0 {

		pdf.Cell(0, 8, "None")

		pdf.Ln(4)

	} else {

		for _, inc := range it.Inclusions {

			pdf.Cell(8, 8, "•")

			pdf.Cell(0, 8, inc)

			pdf.Ln(6)

		}

	}

	drawSection("Exclusions")

	if len(it.Exclusions) == 0 {

		pdf.Cell(0, 8, "None")

		pdf.Ln(4)

	} else {

		for _, exc := range it.Exclusions {

			pdf.Cell(8, 8, "•")

			pdf.Cell(0, 8, exc)

			pdf.Ln(6)

		}

	}

	// ─── FOOTER ─────────────────────────────────────────────

	// pdf.SetY(-20)

	// pdf.SetFont("arialunicode", "I", 10)

	// pdf.CellFormat(0, 10, "Generated by Vigovia Itinerary Builder © 2025", "", 0, "C", false, 0, "")

	// Save PDF

	err := pdf.OutputFileAndClose(filepath)

	if err != nil {

		log.Printf("PDF generation failed: %v", err)

		return "", err

	}

	log.Printf("Professional PDF created: %s", filepath)

	return filepath, nil

}
