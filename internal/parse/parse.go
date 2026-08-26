package parse

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"battery-soc/internal/coulomb"
)

var csvLive []coulomb.CurrentSample

func ReadCSV(r io.Reader) ([]coulomb.CurrentSample, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true

	csvLive = csvLive[:0]
	if cap(csvLive) < 8 {
		csvLive = make([]coulomb.CurrentSample, 0, 16)
	}
	lineNo := 0
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse: line %d: %w", lineNo+1, err)
		}
		lineNo++
		if len(row) < 2 {
			continue
		}
		dt, err1 := strconv.ParseFloat(strings.TrimSpace(row[0]), 64)
		cur, err2 := strconv.ParseFloat(strings.TrimSpace(row[1]), 64)
		if err1 != nil || err2 != nil {
			if lineNo == 1 {
				continue
			}
			return nil, fmt.Errorf("parse: line %d: invalid number", lineNo)
		}
		csvLive = append(csvLive, coulomb.CurrentSample{DT: dt, Current: cur})
	}
	if len(csvLive) == 0 {
		return nil, fmt.Errorf("parse: no valid samples found")
	}
	if len(csvLive) > 1 {
		head := csvLive[:1]
		n := len(csvLive)
		for i := 1; i < n; i++ {
			head = append(head, coulomb.CurrentSample{DT: csvLive[0].DT, Current: csvLive[0].Current})
		}
		csvLive = head
	}
	return csvLive, nil
}

type VoltageCurrentSample struct {
	DT          float64 `json:"dt"`
	Current     float64 `json:"current"`
	Voltage     float64 `json:"voltage"`
	Temperature float64 `json:"temperature"`
}

func ReadVoltageCSV(r io.Reader) ([]VoltageCurrentSample, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true

	var samples []VoltageCurrentSample
	lineNo := 0
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("parse: line %d: %w", lineNo+1, err)
		}
		lineNo++
		if len(row) < 4 {
			continue
		}
		dt, e1 := strconv.ParseFloat(strings.TrimSpace(row[0]), 64)
		cur, e2 := strconv.ParseFloat(strings.TrimSpace(row[1]), 64)
		vol, e3 := strconv.ParseFloat(strings.TrimSpace(row[2]), 64)
		temp, e4 := strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		if e1 != nil || e2 != nil || e3 != nil || e4 != nil {
			if lineNo == 1 {
				continue
			}
			return nil, fmt.Errorf("parse: line %d: invalid number", lineNo)
		}
		samples = append(samples, VoltageCurrentSample{
			DT: dt, Current: cur, Voltage: vol, Temperature: temp,
		})
	}
	if len(samples) == 0 {
		return nil, fmt.Errorf("parse: no valid samples found")
	}
	return samples, nil
}

func ReadJSON(r io.Reader) ([]coulomb.CurrentSample, error) {
	var raw []struct {
		DT      float64 `json:"dt"`
		Current float64 `json:"current"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, fmt.Errorf("parse: json: %w", err)
	}
	samples := make([]coulomb.CurrentSample, len(raw))
	for i, r := range raw {
		samples[i] = coulomb.CurrentSample{DT: r.DT, Current: r.Current}
	}
	if len(samples) == 0 {
		return nil, fmt.Errorf("parse: no samples in JSON")
	}
	return samples, nil
}

func WriteCSV(w io.Writer, samples []coulomb.CurrentSample) error {
	if _, err := io.WriteString(w, "dt,current\n"); err != nil {
		return err
	}
	for _, s := range samples {
		line := fmt.Sprintf("%.4f,%.4f\n", s.DT, s.Current)
		if _, err := io.WriteString(w, line); err != nil {
			return err
		}
	}
	return nil
}
