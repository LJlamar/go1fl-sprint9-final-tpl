package main

// Пишите тесты в этом файле
import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_RandomGenerator_ZeroSize(t *testing.T) {
	size := 0
	slice, err := generateRandomElements(size)

	require.Error(t, err)
	require.Equal(t, size, len(slice))
}

func Test_RandomGenerator_OK(t *testing.T) {
	size := 20
	slice, err := generateRandomElements(size)
	require.NoError(t, err)
	require.Equal(t, size, len(slice))
}

func Test_Maximum_ZeroSize(t *testing.T) {
	data := []int{}
	max, err := maximum(data)
	require.Error(t, err)
	require.Equal(t, -1, max)
}

func Test_Maximum_OneElementInSlice(t *testing.T) {
	data := []int{564576}
	max, err := maximum(data)
	require.NoError(t, err)
	require.Equal(t, data[0], max)
}

func Test_Maximum_OK(t *testing.T) {
	data := []int{0, 1, 2, 3, 4, 5, 6}
	max, err := maximum(data)
	require.NoError(t, err)
	require.Equal(t, 6, max)
}
