package audio

import (
	"encoding/binary"
	"errors"
	"math"
)

func linearInterpolate(sample1, sample2 []byte, width int, frac float64) []byte {
	result := make([]byte, width)

	switch width {
	case 1: // 8-bit samples
		val1 := int8(sample1[0])
		val2 := int8(sample2[0])
		interpolated := float64(val1)*(1-frac) + float64(val2)*frac
		result[0] = byte(int8(interpolated))
	case 2: // 16-bit samples
		val1 := int16(binary.LittleEndian.Uint16(sample1))
		val2 := int16(binary.LittleEndian.Uint16(sample2))
		interpolated := float64(val1)*(1-frac) + float64(val2)*frac
		binary.LittleEndian.PutUint16(result, uint16(int16(interpolated)))
	case 4: // 32-bit samples
		val1 := int32(binary.LittleEndian.Uint32(sample1))
		val2 := int32(binary.LittleEndian.Uint32(sample2))
		interpolated := float64(val1)*(1-frac) + float64(val2)*frac
		binary.LittleEndian.PutUint32(result, uint32(int32(interpolated)))
	}

	return result
}

func ConvertAudio(data []byte, audioStart Chunk, dstSampleRate, dstChannels int) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("input data is empty")
	}
	if audioStart.Width <= 0 || audioStart.Channels <= 0 || audioStart.Rate <= 0 {
		return nil, errors.New("invalid audio format parameters")
	}
	if dstSampleRate <= 0 || dstChannels <= 0 {
		return nil, errors.New("invalid destination parameters")
	}

	expectedSrcSize := len(data) - (len(data) % (audioStart.Width * audioStart.Channels))
	if expectedSrcSize != len(data) {
		data = data[:expectedSrcSize]
	}

	srcNumSamples := len(data) / audioStart.Width / audioStart.Channels
	if srcNumSamples == 0 {
		return nil, errors.New("insufficient input data")
	}

	dstNumSamples := int(math.Ceil(float64(srcNumSamples) * float64(dstSampleRate) / float64(audioStart.Rate)))
	dstSize := dstNumSamples * dstChannels * audioStart.Width
	output := make([]byte, dstSize)

	for dstSampleIdx := 0; dstSampleIdx < dstNumSamples; dstSampleIdx++ {
		srcSamplePos := float64(dstSampleIdx) * float64(audioStart.Rate) / float64(dstSampleRate)
		srcSampleIdx := int(srcSamplePos)
		frac := srcSamplePos - float64(srcSampleIdx)

		if srcSampleIdx >= srcNumSamples {
			srcSampleIdx = srcNumSamples - 1
			frac = 0
		}

		for dstChannel := 0; dstChannel < dstChannels; dstChannel++ {
			srcChannel := dstChannel
			if srcChannel >= audioStart.Channels {
				if dstChannels == 1 && audioStart.Channels > 1 {
					srcChannel = -1
				} else {
					srcChannel = 0
				}
			}

			dstOffset := (dstSampleIdx*dstChannels + dstChannel) * audioStart.Width

			if srcChannel == -1 {
				samples := make([][]byte, audioStart.Channels)
				nextSamples := make([][]byte, audioStart.Channels)

				for ch := 0; ch < audioStart.Channels; ch++ {
					srcOffset := (srcSampleIdx*audioStart.Channels + ch) * audioStart.Width
					if srcOffset+audioStart.Width <= len(data) {
						samples[ch] = data[srcOffset : srcOffset+audioStart.Width]

						if srcSampleIdx+1 < srcNumSamples {
							nextSrcOffset := ((srcSampleIdx+1)*audioStart.Channels + ch) * audioStart.Width
							nextSamples[ch] = data[nextSrcOffset : nextSrcOffset+audioStart.Width]
						} else {
							nextSamples[ch] = samples[ch]
						}
					}
				}

				avgSample := make([]byte, audioStart.Width)
				switch audioStart.Width {
				case 1: // 8-bit samples
					var sum int32
					for _, sample := range samples {
						if sample != nil {
							sum += int32(int8(sample[0]))
						}
					}
					avg1 := byte(int8(sum / int32(audioStart.Channels)))

					sum = 0
					for _, sample := range nextSamples {
						if sample != nil {
							sum += int32(int8(sample[0]))
						}
					}
					avg2 := byte(int8(sum / int32(audioStart.Channels)))

					interpolated := float64(int8(avg1))*(1-frac) + float64(int8(avg2))*frac
					avgSample[0] = byte(int8(interpolated))
				case 2: // 16-bit samples
					var sum int32
					for _, sample := range samples {
						if sample != nil {
							sum += int32(int16(binary.LittleEndian.Uint16(sample)))
						}
					}
					avg1 := int16(sum / int32(audioStart.Channels))

					sum = 0
					for _, sample := range nextSamples {
						if sample != nil {
							sum += int32(int16(binary.LittleEndian.Uint16(sample)))
						}
					}
					avg2 := int16(sum / int32(audioStart.Channels))

					interpolated := float64(avg1)*(1-frac) + float64(avg2)*frac
					binary.LittleEndian.PutUint16(avgSample, uint16(int16(interpolated)))
				case 4: // 32-bit samples
					var sum int64
					for _, sample := range samples {
						if sample != nil {
							sum += int64(int32(binary.LittleEndian.Uint32(sample)))
						}
					}
					avg1 := int32(sum / int64(audioStart.Channels))

					sum = 0
					for _, sample := range nextSamples {
						if sample != nil {
							sum += int64(int32(binary.LittleEndian.Uint32(sample)))
						}
					}
					avg2 := int32(sum / int64(audioStart.Channels))

					interpolated := float64(avg1)*(1-frac) + float64(avg2)*frac
					binary.LittleEndian.PutUint32(avgSample, uint32(int32(interpolated)))
				}

				if dstOffset+audioStart.Width <= len(output) {
					copy(output[dstOffset:], avgSample)
				}
			} else {
				srcOffset := (srcSampleIdx*audioStart.Channels + srcChannel) * audioStart.Width
				if srcOffset+audioStart.Width <= len(data) {
					sample1 := data[srcOffset : srcOffset+audioStart.Width]
					var sample2 []byte

					if srcSampleIdx+1 < srcNumSamples {
						nextSrcOffset := ((srcSampleIdx+1)*audioStart.Channels + srcChannel) * audioStart.Width
						if nextSrcOffset+audioStart.Width <= len(data) {
							sample2 = data[nextSrcOffset : nextSrcOffset+audioStart.Width]
						} else {
							sample2 = sample1
						}
					} else {
						sample2 = sample1
					}

					interpolated := linearInterpolate(sample1, sample2, audioStart.Width, frac)
					if dstOffset+audioStart.Width <= len(output) {
						copy(output[dstOffset:], interpolated)
					}
				}
			}
		}
	}

	return output, nil
}
