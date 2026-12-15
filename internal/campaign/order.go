package campaign

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

var runOrderHeader = []string{"slot", "block", "project", "repetition", "position", "arm", "block_order"}

func LoadRunOrder(r io.Reader) ([]Slot, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = len(runOrderHeader)
	header, err := reader.Read()
	if err != nil {
		return nil, ErrInvalid
	}
	for i, want := range runOrderHeader {
		if header[i] != want {
			return nil, ErrInvalid
		}
	}
	var slots []Slot
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, ErrInvalid
		}
		slot, err := strconv.Atoi(record[0])
		if err != nil {
			return nil, ErrInvalid
		}
		repetition, err := strconv.Atoi(record[3])
		if err != nil {
			return nil, ErrInvalid
		}
		position, err := strconv.Atoi(record[4])
		if err != nil {
			return nil, ErrInvalid
		}
		if record[6] == "" {
			return nil, fmt.Errorf("%w: empty block order", ErrInvalid)
		}
		slots = append(slots, Slot{
			Slot: slot, Block: record[1], Project: record[2],
			Repetition: repetition, Position: position, Arm: record[5],
		})
	}
	if err := validateSlots(slots); err != nil {
		return nil, err
	}
	return slots, nil
}
