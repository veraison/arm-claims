// Copyright 2026 Contributors to the Veraison project.
// SPDX-License-Identifier: Apache-2.0

package arm_claims

import (
	_ "crypto/sha256" // used hash algorithms need to be imported explicitly

	"github.com/veraison/eat"
)

type PlatformClaims struct {
	Nonce        *eat.Nonce    `cbor:"10,keyasint" json:"arm-platform-challenge"`
	Profile      *eat.Profile  `cbor:"265,keyasint" json:"arm-platform-profile"`
	ClientID     *int32        `cbor:"2394,keyasint" json:"arm-platform-client-id"`
	ImplID       *[]byte       `cbor:"2396,keyasint" json:"arm-platform-implementation-id"`
	InstID       *eat.UEID     `cbor:"256,keyasint" json:"arm-platform-instance-id"`
	VSI          *string       `cbor:"2400,keyasint,omitempty" json:"arm-platform-verification-service-indicator,omitempty"`
	SwComponents ISwComponents `cbor:"2399,keyasint" json:"arm-platform-software-components"`
}
