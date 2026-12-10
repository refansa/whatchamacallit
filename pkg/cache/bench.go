// MIT License
//
// Copyright (c) 2026 Muhammad Refansa Ali Muzky
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package cache

// Reference documentation:
// https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html
// https://www.amd.com/system/files/TechDocs/24594.pdf

import (
	"errors"
	"math/rand/v2"
	"runtime"
	"sort"
	"strconv"
	"time"
)

const (
	bytesPerWord = 8
	bitsPerByte  = 8
	bytesPerMB   = 1_000_000
)

const (
	workingSetMultiple      = 2
	measureRuns             = 3
	minimumWorkingSetBytes  = 4 * bytesPerKB
	minimumWorkingSetWords  = minimumWorkingSetBytes / bytesPerWord
	sequentialTargetBytes   = 256 * bytesPerMB
	sequentialBasePasses    = 4
	maximumSequentialPasses = 4096
	warmupDuration          = 30 * time.Millisecond
	frequencyWarmupDuration = 150 * time.Millisecond
	accumulatorCount        = 8
	randomIterationMultiple = 4
	randomMinimumIterations = 1 << 12
	randomMaximumIterations = 1 << 16
	chaseSeed               = 1
)

var (
	errInvalidTest  = errors.New("cache test index out of range")
	errUnusableTest = errors.New("cache test requires unavailable instructions")
	benchmarkSink   uint64
)

func Measure(levels []Level, test Test) ([]float64, error) {
	spec, ok := testSpecFor(test)
	if !ok {
		return nil, errInvalidTest
	}
	if !test.Available(CurrentFeatures()) {
		return nil, errUnusableTest
	}
	speeds := make([]float64, len(levels))
	if len(levels) == 0 {
		return speeds, nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	restore := pinCPU()
	defer restore()
	warmupFrequency()
	for index, level := range levels {
		speeds[index] = measureLevel(level, spec)
	}
	runtime.KeepAlive(benchmarkSink)
	return speeds, nil
}

func warmupFrequency() {
	deadline := cpuTime() + frequencyWarmupDuration
	value := uint64(1)
	for cpuTime() < deadline {
		for range 4096 {
			value = value*1664525 + 1013904223
		}
	}
	benchmarkSink ^= value
}

func measureLevel(level Level, spec testSpec) float64 {
	return medianSpeed(measureLevelSpeeds(workingSetWords(level), spec))
}

func workingSetWords(level Level) int {
	words := level.SizeKB * bytesPerKB * workingSetMultiple / bytesPerWord
	if words < minimumWorkingSetWords {
		words = minimumWorkingSetWords
	}
	return words
}

func measureLevelSpeeds(words int, spec testSpec) []float64 {
	if spec.random {
		return measureRandom(words, spec)
	}
	return measureSequential(words, spec)
}

func measureSequential(words int, spec testSpec) []float64 {
	buffer := make([]uint64, words)
	for index := range buffer {
		buffer[index] = uint64(index)
	}
	width := spec.width
	if width == registerWidth {
		width = strconv.IntSize / bitsPerByte
	}
	wordsPerOperation := width / bytesPerWord
	if wordsPerOperation < 1 {
		wordsPerOperation = 1
	}
	workingBytes := words * bytesPerWord
	passes := sequentialTargetBytes / workingBytes
	if passes < sequentialBasePasses {
		passes = sequentialBasePasses
	}
	if passes > maximumSequentialPasses {
		passes = maximumSequentialPasses
	}
	totalBytes := float64(passes) * float64(workingBytes)
	warmupDeadline := cpuTime() + warmupDuration
	for cpuTime() < warmupDeadline {
		for range passes {
			runSequential(buffer, wordsPerOperation, spec.operation)
		}
	}
	speeds := make([]float64, measureRuns)
	for run := range speeds {
		start := cpuTime()
		for range passes {
			runSequential(buffer, wordsPerOperation, spec.operation)
		}
		speeds[run] = throughput(totalBytes, cpuTime()-start)
	}
	return speeds
}

func sumWords(buffer []uint64, wordsPerOperation int) uint64 {
	if wordsPerOperation <= 1 {
		return sumSingleWord(buffer)
	}
	var sum [accumulatorCount]uint64
	block := accumulatorCount * wordsPerOperation
	offset := 0
	for ; offset+block <= len(buffer); offset += block {
		for lane := range accumulatorCount {
			sum[lane] += readLane(buffer, offset+lane*wordsPerOperation, wordsPerOperation)
		}
	}
	for ; offset+wordsPerOperation <= len(buffer); offset += wordsPerOperation {
		sum[0] += readLane(buffer, offset, wordsPerOperation)
	}
	total := uint64(0)
	for _, value := range sum {
		total ^= value
	}
	return total
}

func sumSingleWord(buffer []uint64) uint64 {
	var first, second, third, fourth, fifth, sixth, seventh, eighth uint64
	index := 0
	limit := len(buffer) - len(buffer)%accumulatorCount
	for ; index < limit; index += accumulatorCount {
		first += buffer[index]
		second += buffer[index+1]
		third += buffer[index+2]
		fourth += buffer[index+3]
		fifth += buffer[index+4]
		sixth += buffer[index+5]
		seventh += buffer[index+6]
		eighth += buffer[index+7]
	}
	for ; index < len(buffer); index++ {
		first += buffer[index]
	}
	return first ^ second ^ third ^ fourth ^ fifth ^ sixth ^ seventh ^ eighth
}

func readLane(buffer []uint64, offset, words int) uint64 {
	value := uint64(0)
	for word := range words {
		value += buffer[offset+word]
	}
	return value
}

func runSequential(buffer []uint64, wordsPerOperation int, op operation) {
	switch op {
	case operationRead:
		benchmarkSink = sumWords(buffer, wordsPerOperation)
	case operationWrite:
		value := uint64(len(buffer))
		for offset := 0; offset+wordsPerOperation <= len(buffer); offset += wordsPerOperation {
			for word := range wordsPerOperation {
				buffer[offset+word] = value + uint64(word)
			}
		}
		benchmarkSink = value
	case operationCopy:
		for offset := 0; offset+wordsPerOperation <= len(buffer); offset += wordsPerOperation {
			for word := range wordsPerOperation {
				buffer[offset+word] = buffer[len(buffer)-1-offset-word]
			}
		}
		benchmarkSink = buffer[0]
	}
}

func measureRandom(words int, spec testSpec) []float64 {
	start, links := buildChase(words)
	var target []uint64
	if spec.operation != operationRead {
		target = make([]uint64, words)
	}
	width := spec.width
	if width == registerWidth {
		width = strconv.IntSize / bitsPerByte
	}
	wordsPerOperation := width / bytesPerWord
	if wordsPerOperation < 1 {
		wordsPerOperation = 1
	}
	iterations := words * randomIterationMultiple
	if iterations < randomMinimumIterations {
		iterations = randomMinimumIterations
	}
	if iterations > randomMaximumIterations {
		iterations = randomMaximumIterations
	}
	totalBytes := float64(iterations) * float64(width)
	runRandom(links, target, start, iterations, wordsPerOperation, words, spec.operation, 0)
	speeds := make([]float64, measureRuns)
	for run := range speeds {
		started := cpuTime()
		runRandom(links, target, start, iterations, wordsPerOperation, words, spec.operation, uint64(run))
		speeds[run] = throughput(totalBytes, cpuTime()-started)
	}
	if len(target) > 0 {
		benchmarkSink += target[start]
	}
	return speeds
}

func runRandom(links, target []uint64, start uint64, iterations, wordsPerOperation, words int, op operation, seed uint64) {
	node := start
	value := seed
	for step := range iterations {
		next := links[node]
		switch op {
		case operationRead:
			sum := uint64(0)
			for word := range wordsPerOperation {
				index := node + uint64(word)
				if index >= uint64(words) {
					index -= uint64(words)
				}
				sum += links[index]
			}
			benchmarkSink += sum
		case operationWrite:
			value += uint64(step)
			for word := range wordsPerOperation {
				index := node + uint64(word)
				if index >= uint64(words) {
					index -= uint64(words)
				}
				target[index] = value
			}
		case operationCopy:
			for word := range wordsPerOperation {
				index := node + uint64(word)
				if index >= uint64(words) {
					index -= uint64(words)
				}
				target[index] = links[index]
			}
		}
		node = next
	}
}

func buildChase(words int) (uint64, []uint64) {
	permutation := make([]uint64, words)
	for index := range permutation {
		permutation[index] = uint64(index)
	}
	generator := rand.New(rand.NewPCG(chaseSeed, chaseSeed))
	generator.Shuffle(words, func(first, second int) {
		permutation[first], permutation[second] = permutation[second], permutation[first]
	})
	links := make([]uint64, words)
	for index := range words {
		links[permutation[index]] = permutation[(index+1)%words]
	}
	return permutation[0], links
}

func medianSpeed(speeds []float64) float64 {
	sort.Float64s(speeds)
	middle := len(speeds) / 2
	return speeds[middle]
}

func throughput(totalBytes float64, elapsed time.Duration) float64 {
	seconds := elapsed.Seconds()
	if seconds <= 0 {
		return 0
	}
	return totalBytes / seconds / bytesPerMB
}
