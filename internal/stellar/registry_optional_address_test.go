package stellar

import (
	"errors"
	"strings"
	"testing"

	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// TestDecodeOptionalAddress covers decodeOptionalAddress, which decodes a
// Statement's channel field: Rust's Option<Address>, where None arrives as
// ScVal::Void and Some as an Address. Only Void means "no channel". Any
// other non-Address value is an error, never a silent nil, because the
// channel is part of what a statement commits to, and dropping a
// malformed one would turn an mpp_session statement into one that looks
// channel-less.
func TestDecodeOptionalAddress(t *testing.T) {
	var contractRaw [32]byte
	for i := range contractRaw {
		contractRaw[i] = byte(i + 1)
	}
	contractAddr, err := strkey.Encode(strkey.VersionByteContract, contractRaw[:])
	if err != nil {
		t.Fatalf("encode test contract address: %v", err)
	}

	mustAddress := func(addr string) xdr.ScVal {
		t.Helper()
		v, err := ScvAddress(addr)
		if err != nil {
			t.Fatalf("ScvAddress(%q): %v", addr, err)
		}
		return v
	}
	u32 := xdr.Uint32(7)

	tests := []struct {
		name string
		in   xdr.ScVal
		// want is the decoded address, or "" for a nil result.
		want string
		// wantWrongType asks for an *ErrWrongScValType whose Got is this
		// type; wantErr asks for any other error containing this text.
		wantWrongType *xdr.ScValType
		wantErr       string
	}{
		{
			name: "void is None",
			in:   ScvVoid(),
		},
		{
			name: "account address is Some",
			in:   mustAddress(registryOperator),
			want: registryOperator,
		},
		{
			name: "contract address is Some",
			in:   mustAddress(contractAddr),
			want: contractAddr,
		},
		{
			// A U32 where the contract should have sent an Option<Address>
			// is a decoding bug or a contract change. It is not "no channel".
			name:          "non-address value is a wrong-type error, not None",
			in:            xdr.ScVal{Type: xdr.ScValTypeScvU32, U32: &u32},
			wantWrongType: ptrScValType(xdr.ScValTypeScvU32),
		},
		{
			name:          "address type with no address body is a wrong-type error",
			in:            xdr.ScVal{Type: xdr.ScValTypeScvAddress},
			wantWrongType: ptrScValType(xdr.ScValTypeScvAddress),
		},
		{
			name: "account address with no ed25519 key",
			in: xdr.ScVal{Type: xdr.ScValTypeScvAddress, Address: &xdr.ScAddress{
				Type:      xdr.ScAddressTypeScAddressTypeAccount,
				AccountId: &xdr.AccountId{Type: xdr.PublicKeyTypePublicKeyTypeEd25519},
			}},
			wantErr: "account type but no ed25519 key",
		},
		{
			name: "contract address with no contract id",
			in: xdr.ScVal{Type: xdr.ScValTypeScvAddress, Address: &xdr.ScAddress{
				Type: xdr.ScAddressTypeScAddressTypeContract,
			}},
			wantErr: "contract type but no contract id",
		},
		{
			// DecodeAddress knows only account and contract addresses, so
			// a muxed account is reported as unsupported rather than
			// decoded as if it were a plain account.
			name: "muxed account address is unsupported",
			in: xdr.ScVal{Type: xdr.ScValTypeScvAddress, Address: &xdr.ScAddress{
				Type: xdr.ScAddressTypeScAddressTypeMuxedAccount,
			}},
			wantErr: "unsupported ScAddress type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeOptionalAddress(tt.in)

			if tt.wantWrongType != nil || tt.wantErr != "" {
				if err == nil {
					t.Fatalf("decodeOptionalAddress returned %v, want an error", deref(got))
				}
				if got != nil {
					t.Errorf("decodeOptionalAddress returned %q alongside error %v, want nil", *got, err)
				}
				if tt.wantWrongType != nil {
					var wrongType *ErrWrongScValType
					if !errors.As(err, &wrongType) {
						t.Fatalf("error = %v, want an *ErrWrongScValType", err)
					}
					if wrongType.Want != xdr.ScValTypeScvAddress || wrongType.Got != *tt.wantWrongType {
						t.Errorf("ErrWrongScValType = {Want:%s Got:%s}, want {Want:%s Got:%s}",
							wrongType.Want, wrongType.Got, xdr.ScValTypeScvAddress, *tt.wantWrongType)
					}
				}
				if tt.wantErr != "" && !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("error = %q, want it to contain %q", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("decodeOptionalAddress returned unexpected error: %v", err)
			}
			if tt.want == "" {
				if got != nil {
					t.Errorf("decodeOptionalAddress = %q, want nil (None)", *got)
				}
				return
			}
			if got == nil || *got != tt.want {
				t.Errorf("decodeOptionalAddress = %v, want %q", deref(got), tt.want)
			}
		})
	}
}

// TestDecodeOptionalAddress_RoundTripsScvOptionalAddress checks that
// decodeOptionalAddress reverses scvOptionalAddress, as its doc comment
// claims, for both None and Some.
func TestDecodeOptionalAddress_RoundTripsScvOptionalAddress(t *testing.T) {
	addr := registryConsumer
	tests := []struct {
		name string
		in   *string
	}{
		{name: "None", in: nil},
		{name: "Some", in: &addr},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := scvOptionalAddress(tt.in)
			if err != nil {
				t.Fatalf("scvOptionalAddress: %v", err)
			}
			got, err := decodeOptionalAddress(encoded)
			if err != nil {
				t.Fatalf("decodeOptionalAddress: %v", err)
			}
			if deref(got) != deref(tt.in) || (got == nil) != (tt.in == nil) {
				t.Errorf("round trip = %v, want %v", deref(got), deref(tt.in))
			}
		})
	}
}

func ptrScValType(v xdr.ScValType) *xdr.ScValType { return &v }

// deref renders an optional address for a failure message.
func deref(s *string) string {
	if s == nil {
		return "<nil>"
	}
	return *s
}
