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
	"log"
	"regexp"
	"strings"

	"github.com/SENERGY-Platform/models/go/models"
	"github.com/google/uuid"
)

var hexRex = regexp.MustCompile(`0x([0-9a-fA-F]+)`)

const (
	deviceTypePrefix      = "urn:infai:ses:device-type:"
	serviceIdPrefix       = "urn:infai:ses:service:"
	wmbusDecryptedService = "decrypted"
)

func DeviceTypeId(manufacturer, meterType, version string, namespace uuid.UUID) (deviceTypeId string, err error) {
	hexBytes := []byte{}
	p := hexRex.FindStringSubmatch(manufacturer)
	if len(p) != 2 {
		return "", errors.New("invalid manufacturer data")
	}
	if len(p[1])%2 != 0 {
		p[1] = "0" + p[1]
	}
	pHex, err := hex.DecodeString(p[1])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	p = hexRex.FindStringSubmatch(version)
	if len(p) != 2 {
		return "", errors.New("invalid version data")
	}
	pHex, err = hex.DecodeString(p[1])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	p = hexRex.FindStringSubmatch(meterType)
	if len(p) != 2 {
		return "", errors.New("invalid type data")
	}
	pHex, err = hex.DecodeString(p[1])
	if err != nil {
		return "", err
	}
	hexBytes = append(hexBytes, pHex...)

	deviceTypeUUId := uuid.NewSHA1(namespace, hexBytes)
	return deviceTypePrefix + deviceTypeUUId.String(), nil
}

func DeviceType(deviceTypeId, manufacturer, meterType, version, wmbusDeviceClassId, senergyProtocolId, senergyProtocolSegment string, values map[string]any) models.DeviceType {
	subContentVariables := []models.ContentVariable{}
	for key, value := range values {
		t := models.Type("")
		switch value.(type) {
		case string:
			t = models.String
		case int64, int, int16, int32, int8, uint32, uint64, uint16, uint8, uint:
			t = models.Integer
		case float64, float32:
			t = models.Float
		case bool:
			t = models.Boolean
		default:
			log.Println("unknown type")
			continue
		}
		subContentVariables = append(subContentVariables, models.ContentVariable{
			Name: key,
			Type: t,
		})
	}

	deviceTypeIdSuffix := strings.TrimPrefix(deviceTypeId, deviceTypePrefix)

	dt := models.DeviceType{
		Id:          deviceTypeId,
		Name:        manufacturer + " " + meterType + " Version " + version,
		Description: "WMBus DeviceType",
		Services: []models.Service{{
			Id:          serviceIdPrefix + deviceTypeIdSuffix,
			LocalId:     wmbusDecryptedService,
			Name:        wmbusDecryptedService,
			Description: "Gets a decoded wireless meter bus message",
			Interaction: models.EVENT,
			ProtocolId:  senergyProtocolId,
		}},
		DeviceClassId: wmbusDeviceClassId,
		Attributes: []models.Attribute{
			{
				Key:   "wmbus/manufacturer",
				Value: manufacturer,
			},
			{
				Key:   "wmbus/devicetype",
				Value: meterType,
			},
			{
				Key:   "wmbus/version",
				Value: version,
			},
		},
	}

	if len(subContentVariables) > 0 {
		dt.Services[0].Outputs = []models.Content{{
			ContentVariable: models.ContentVariable{
				Name:                "root",
				Type:                models.Structure,
				SubContentVariables: subContentVariables,
			},
			Serialization:     "json",
			ProtocolSegmentId: senergyProtocolSegment,
		}}
	}
	return dt
}
