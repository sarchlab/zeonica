// Package opcodetest holds the expected results of the scalar opcodes. The
// cycle-accurate emulator (core) and the functional simulator (verify) are both
// tested against this table, so that they cannot drift apart.
package opcodetest

import (
	"math"

	"github.com/sarchlab/zeonica/cgra"
)

// Case is one evaluation of an opcode.
type Case struct {
	OpCode string
	Srcs   []cgra.Data
	Want   cgra.Data
}

func on(v uint32) cgra.Data  { return cgra.NewScalarWithPred(v, true) }
func off(v uint32) cgra.Data { return cgra.NewScalarWithPred(v, false) }
func neg(v int32) cgra.Data  { return on(uint32(-v)) }
func f32(v float32) cgra.Data {
	return on(math.Float32bits(v))
}

func unary(op string, src, want cgra.Data) Case {
	return Case{OpCode: op, Srcs: []cgra.Data{src}, Want: want}
}

func binary(op string, a, b, want cgra.Data) Case {
	return Case{OpCode: op, Srcs: []cgra.Data{a, b}, Want: want}
}

func ternary(op string, a, b, c, want cgra.Data) Case {
	return Case{OpCode: op, Srcs: []cgra.Data{a, b, c}, Want: want}
}

// Shared returns the cases that both simulators must satisfy. Values are only
// meaningful when Want.Pred is true.
func Shared() []Case {
	var cases []Case
	cases = append(cases, arithmeticCases()...)
	cases = append(cases, bitwiseCases()...)
	cases = append(cases, floatCases()...)
	cases = append(cases, compareCases()...)
	cases = append(cases, moveCases()...)
	cases = append(cases, predicateCases()...)
	return cases
}

func arithmeticCases() []Case {
	return []Case{
		binary("ADD", on(7), neg(9), neg(2)),
		binary("ADD", on(math.MaxInt32), on(1), on(1<<31)),
		binary("SUB", on(3), on(5), neg(2)),
		binary("MUL", neg(3), on(5), neg(15)),
		binary("DIV", on(7), on(2), on(3)),
		binary("DIV", neg(6), on(2), neg(3)),
		binary("DIV", neg(7), on(2), neg(3)),
		binary("DIV", on(6), off(0), off(0)),
		ternary("MUL_ADD", neg(2), on(3), on(10), on(4)),
		// The systolic kernels feed the first partial sum without a predicate, so
		// MUL_ADD ignores the predicate of the addend.
		ternary("MUL_ADD", on(2), on(3), off(4), on(10)),
		ternary("MUL_ADD", on(2), off(3), on(4), off(0)),
		binary("GEP", on(16), on(5), on(21)),
	}
}

func bitwiseCases() []Case {
	return []Case{
		binary("AND", on(0b1100), on(0b1010), on(0b1000)),
		binary("OR", on(0b1100), on(0b1010), on(0b1110)),
		binary("XOR", on(0b1100), on(0b1010), on(0b0110)),
		binary("SHL", on(3), on(4), on(48)),
		binary("SHL", on(1), on(32), on(0)),
		binary("LRS", on(48), on(4), on(3)),
		binary("LRS", on(0x80000000), on(31), on(1)),
		unary("NOT", on(0), on(1)),
		unary("NOT", on(5), on(0)),
		unary("NOT", off(0), off(0)),
	}
}

func floatCases() []Case {
	inf := float32(math.Inf(1))
	return []Case{
		binary("FADD", f32(1.5), f32(-0.25), f32(1.25)),
		binary("FADD", f32(inf), f32(1), f32(inf)),
		binary("FSUB", f32(1.5), f32(2), f32(-0.5)),
		binary("FMUL", f32(1.5), f32(-4), f32(-6)),
		ternary("FMUL_FADD", f32(2), f32(3), f32(0.5), f32(6.5)),
		// The product is rounded before the addition. A fused one would give 0x1p-24.
		ternary("FMUL_FADD", f32(1+0x1p-12), f32(1+0x1p-12), f32(-1-0x1p-11), f32(0)),
		ternary("FMUL_FADD", off(6), on(2), on(3), off(0)),
		ternary("FMUL_FADD", on(6), off(2), on(3), off(0)),
		ternary("FMUL_FADD", on(6), on(2), off(3), off(0)),
	}
}

func compareCases() []Case {
	cases := []Case{
		binary("ICMP_EQ", on(5), on(5), on(1)),
		binary("ICMP_EQ", on(5), on(6), on(0)),
		binary("CMP_EXPORT", on(5), on(5), on(1)),
		binary("CMP_EXPORT", on(5), on(6), on(0)),
		binary("ICMP_ULT", neg(1), on(1), on(0)),
		binary("ICMP_ULT", on(1), neg(1), on(1)),
	}
	for _, op := range []string{"ICMP_SLT", "LT_EX"} {
		cases = append(cases,
			binary(op, neg(1), on(1), on(1)),
			binary(op, on(1), neg(1), on(0)),
			binary(op, on(1), on(1), on(0)),
		)
	}
	return append(cases,
		binary("ICMP_SGT", on(1), neg(1), on(1)),
		binary("ICMP_SGT", neg(1), on(1), on(0)),
		binary("ICMP_SGT", on(1), on(1), on(0)),
		binary("ICMP_SGE", on(1), neg(1), on(1)),
		binary("ICMP_SGE", neg(1), on(1), on(0)),
		binary("ICMP_SGE", on(1), on(1), on(1)),
	)
}

func moveCases() []Case {
	cases := []Case{unary("CONSTANT", on(9), on(9))}
	for _, op := range []string{"MOV", "DATA_MOV", "CTRL_MOV", "SEXT", "ZEXT", "CAST_TRUNC"} {
		cases = append(cases, unary(op, neg(9), neg(9)), unary(op, off(9), off(9)))
	}
	return append(cases,
		ternary("SEL", on(1), on(10), on(20), on(10)),
		ternary("SEL", on(0), on(10), on(20), on(20)),
		ternary("SEL", off(1), on(10), on(20), off(0)),
		ternary("SEL", on(1), on(10), off(20), off(0)),
		binary("GRANT_PREDICATE", on(9), on(1), on(9)),
		binary("GRANT_PREDICATE", on(9), on(0), off(9)),
		binary("GRANT_PREDICATE", on(9), off(1), off(9)),
		binary("GRANT_PREDICATE", off(9), on(1), off(9)),
		binary("PHI", on(1), off(2), on(1)),
		binary("PHI", off(1), on(2), on(2)),
		binary("PHI", off(1), off(2), off(0)),
	)
}

// predicateCases checks that two-operand opcodes are valid only if both
// operands are, as in the VectorCGRA functional units.
func predicateCases() []Case {
	ops := []string{
		"ADD", "SUB", "MUL", "DIV", "GEP", "AND", "OR", "XOR", "SHL", "LRS", "FADD", "FSUB", "FMUL",
		"ICMP_EQ", "CMP_EXPORT", "ICMP_ULT", "ICMP_SLT", "LT_EX", "ICMP_SGT", "ICMP_SGE",
	}
	cases := make([]Case, 0, 3*len(ops))
	for _, op := range ops {
		cases = append(cases,
			binary(op, on(6), off(2), off(0)),
			binary(op, off(6), on(2), off(0)),
			binary(op, off(6), off(2), off(0)),
		)
	}
	return cases
}

// VerifyOnly returns the cases of opcodes that the functional simulator supports
// but the cycle-accurate emulator does not. Move a case to Shared when core
// gains the opcode.
func VerifyOnly() []Case {
	return []Case{
		binary("ICMP_SLE", neg(1), on(1), on(1)),
		binary("ICMP_SLE", on(1), neg(1), on(0)),
		binary("ICMP_SNE", on(1), on(2), on(1)),
		binary("ICMP_SNE", on(2), on(2), on(0)),
		binary("FDIV", f32(3), f32(-2), f32(-1.5)),
		binary("LLS", on(3), on(4), on(48)),
		unary("GPRED", on(7), on(7)),
		unary("CAST_FPTOSI", f32(-2.75), neg(2)),
	}
}
