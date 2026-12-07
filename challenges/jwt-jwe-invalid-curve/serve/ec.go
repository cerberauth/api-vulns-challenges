package serve

import (
	"crypto/elliptic"
	"math/big"
)

// point is an affine point on a short Weierstrass curve y^2 = x^3 - 3x + b
// over the P-256 field; nil is the point at infinity.
//
// The group law below never uses b, so it happily computes on a point that is
// not on P-256 (it then lives on another curve with the same a and field),
// which is exactly what an invalid curve attack relies on.
type point struct{ x, y *big.Int }

var p256 = elliptic.P256().Params()

func modInv(a *big.Int) *big.Int { return new(big.Int).ModInverse(a, p256.P) }

func add(p, q *point) *point {
	if p == nil {
		return q
	}
	if q == nil {
		return p
	}
	var lambda *big.Int
	if p.x.Cmp(q.x) == 0 {
		sum := new(big.Int).Add(p.y, q.y)
		if sum.Mod(sum, p256.P).Sign() == 0 {
			return nil
		}
		// doubling: (3x^2 + a) / 2y with a = -3
		num := new(big.Int).Mul(p.x, p.x)
		num.Mul(num, big.NewInt(3))
		num.Sub(num, big.NewInt(3))
		den := new(big.Int).Lsh(p.y, 1)
		lambda = num.Mul(num, modInv(den.Mod(den, p256.P)))
	} else {
		num := new(big.Int).Sub(q.y, p.y)
		den := new(big.Int).Sub(q.x, p.x)
		den.Mod(den, p256.P)
		lambda = num.Mul(num, modInv(den))
	}
	lambda.Mod(lambda, p256.P)
	x := new(big.Int).Mul(lambda, lambda)
	x.Sub(x, p.x)
	x.Sub(x, q.x)
	x.Mod(x, p256.P)
	y := new(big.Int).Sub(p.x, x)
	y.Mul(y, lambda)
	y.Sub(y, p.y)
	y.Mod(y, p256.P)
	return &point{x, y}
}

func scalarMult(p *point, k *big.Int) *point {
	var r *point
	for i := k.BitLen() - 1; i >= 0; i-- {
		r = add(r, r)
		if k.Bit(i) == 1 {
			r = add(r, p)
		}
	}
	return r
}

// onCurve reports whether the point satisfies the P-256 equation.
func onCurve(x, y *big.Int) bool {
	if x.Sign() < 0 || y.Sign() < 0 || x.Cmp(p256.P) >= 0 || y.Cmp(p256.P) >= 0 {
		return false
	}
	return elliptic.P256().IsOnCurve(x, y)
}
