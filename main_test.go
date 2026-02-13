package main

import "testing"

func TestGenerateRandomElements_SizeZero(t *testing.T) {
	result := generateRandomElements(0)

	if len(result) != 0 {
		t.Errorf("expected empty slice, got length %d", len(result))
	}
}

func TestGenerateRandomElements_NegativeSize(t *testing.T) {
	result := generateRandomElements(-10)

	if len(result) != 0 {
		t.Errorf("expected empty slice for negative size, got length %d", len(result))
	}
}

func TestGenerateRandomElements_CorrectSize(t *testing.T) {
	size := 100
	result := generateRandomElements(size)

	if len(result) != size {
		t.Errorf("expected slice size %d, got %d", size, len(result))
	}
}

func TestGenerateRandomElements_PositiveValues(t *testing.T) {
	result := generateRandomElements(1000)

	for i, v := range result {
		if v <= 0 {
			t.Errorf("expected positive number at index %d, got %d", i, v)
		}
	}
}

func TestMaximum_EmptySlice(t *testing.T) {
	result := maximum([]int{})

	if result != 0 {
		t.Errorf("expected 0 for empty slice, got %d", result)
	}
}

func TestMaximum_SingleElement(t *testing.T) {
	result := maximum([]int{42})

	if result != 42 {
		t.Errorf("expected 42, got %d", result)
	}
}

func TestMaximum_AllEqual(t *testing.T) {
	result := maximum([]int{5, 5, 5, 5})

	if result != 5 {
		t.Errorf("expected 5, got %d", result)
	}
}

func TestMaximum_NormalCase(t *testing.T) {
	data := []int{1, 3, 2, 10, 4, 7}

	result := maximum(data)

	if result != 10 {
		t.Errorf("expected 10, got %d", result)
	}
}

func TestMaximum_MaxAtBeginning(t *testing.T) {
	data := []int{99, 1, 2, 3}

	result := maximum(data)

	if result != 99 {
		t.Errorf("expected 99, got %d", result)
	}
}

func TestMaximum_MaxAtEnd(t *testing.T) {
	data := []int{1, 2, 3, 100}

	result := maximum(data)

	if result != 100 {
		t.Errorf("expected 100, got %d", result)
	}
}
