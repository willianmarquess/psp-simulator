// Package qrcode implements dynamic BR Code encoding for Pix locations.
package qrcode

import (
	"fmt"
	"net/url"
	"strings"
)

func tlv(tag, value string) string { return fmt.Sprintf("%s%02d%s", tag, len(value), value) }

// Dynamic encodes a Pix dynamic location with CRC-16/CCITT-FALSE.
func Dynamic(location string) (string, error) {
	u, err := url.Parse(location)
	if err != nil || u.Host == "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return "", fmt.Errorf("invalid Pix location")
	}
	address := strings.TrimPrefix(location, u.Scheme+"://")
	if len(address) > 77 {
		return "", fmt.Errorf("Pix location exceeds 77 bytes")
	}
	payload := tlv("00", "01") + tlv("01", "12") + tlv("26", tlv("00", "br.gov.bcb.pix")+tlv("25", address)) + tlv("52", "0000") + tlv("53", "986") + tlv("58", "BR") + tlv("59", "PSP SIMULATOR") + tlv("60", "SAO PAULO") + tlv("62", tlv("05", "***")) + "6304"
	crc := uint16(0xffff)
	for _, b := range []byte(payload) {
		crc ^= uint16(b) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x1021
			} else {
				crc <<= 1
			}
		}
	}
	return fmt.Sprintf("%s%04X", payload, crc), nil
}
