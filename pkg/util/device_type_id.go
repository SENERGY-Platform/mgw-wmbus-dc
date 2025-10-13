/*
 * Copyright (c) 2025 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package util

import (
	"encoding/hex"
	"errors"
	"regexp"

	"github.com/google/uuid"
)

var hexRex = regexp.MustCompile(`0x([0-9a-fA-F]+)`)

const (
	deviceTypePrefix = "urn:infai:ses:device-type:"
)

func DeviceTypeId(manufacturer, meterType, version string, namespace uuid.UUID) (deviceTypeId string, err error) {
	hexBytes := []byte{}
	p := hexRex.FindStringSubmatch(manufacturer)
	if len(p) != 1 {
		return "", errors.New("invalid manufacturer data")
	}
	pHex, err := hex.DecodeString(p[0])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	p = hexRex.FindStringSubmatch(version)
	if len(p) != 1 {
		return "", errors.New("invalid version data")
	}
	pHex, err = hex.DecodeString(p[0])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	p = hexRex.FindStringSubmatch(meterType)
	if len(p) != 1 {
		return "", errors.New("invalid type data")
	}
	pHex, err = hex.DecodeString(p[0])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	deviceTypeUUId := uuid.NewSHA1(namespace, hexBytes)
	return deviceTypePrefix + deviceTypeUUId.String(), nil
}
