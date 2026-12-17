package http

// Libraries/SPTushonka.Server.Core/Utils/RequestEncryptionUtil.cs

import (
	"encoding/binary"
	"fmt"
)

func Deshuffle(data []byte) ([]byte, error) {
	n := len(data)
	if n < 4 {
		return data, nil
	}

	offset := int64(n % 2731)
	for i := 1; i < n; i++ {
		j := entry(int64(i)+offset) % uint32(i)
		data[i], data[j] = data[j], data[i]
	}

	payloadLength := int32(binary.LittleEndian.Uint32(data[0:4]))
	if payloadLength < 0 || int(payloadLength) > n-4 {
		return nil, fmt.Errorf("deshuffled body carries an impossible length (%d)", payloadLength)
	}
	return data[4 : 4+payloadLength], nil
}

func Shuffle(payload []byte) []byte {
	n := len(payload)
	frame := make([]byte, 4+n)
	binary.LittleEndian.PutUint32(frame[0:4], uint32(n))
	copy(frame[4:], payload)

	offset := int64(len(frame) % 2731)
	for i := len(frame) - 1; i > 0; i-- {
		j := entry(int64(i)+offset) % uint32(i)
		frame[i], frame[j] = frame[j], frame[i]
	}
	return frame
}

func entry(index int64) uint32 {
	v := 1624453*(417645+index) + 1023920427
	return uint32(uint64(v) % 2396496269)
}
