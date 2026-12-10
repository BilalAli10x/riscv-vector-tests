package generator

import (
	"fmt"
	"strings"
)

func (i *Insn) genCodeVs3Rs1mRs2Vm(pos int) []string {
	nfields := getNfields(i.Name)
	combinations := i.combinations(
		nfieldsLMULs(nfields),
		[]SEW{getEEW(i.Name)},
		[]bool{false, true},
		i.rms(),
	)
	res := make([]string, 0, len(combinations))

	for _, c := range combinations[pos:] {
		builder := strings.Builder{}
		builder.WriteString(c.initialize())

		builder.WriteString(i.gWriteRandomData(LMUL(1)))
		builder.WriteString(i.gLoadDataIntoRegisterGroup(0, LMUL(1), SEW(32)))

		vs3 := int(c.LMUL1)
		// Keep the stride at least one segment wide: strided element accesses are unordered, so
		// overlapping segments would have no unique result.
		strideUnit := int(i.vlenb()) * int(c.LMUL1)
		if segBytes := nfields * int(c.SEW) / 8; segBytes > strideUnit {
			strideUnit = segBytes
		}
		for _, s := range []int{1, maxStride} {
			builder.WriteString(i.gWriteIntegerTestData(c.LMUL1*LMUL(nfields), c.SEW, 0))
			for nf := 0; nf < nfields; nf++ {
				builder.WriteString(i.gLoadDataIntoRegisterGroup(vs3+(nf*int(c.LMUL1)), c.LMUL1, c.SEW))
			}

			builder.WriteString(i.gResultDataAddr())

			builder.WriteString("# -------------- TEST BEGIN --------------\n")
			builder.WriteString(fmt.Sprintf("li s0, %d # stride\n", s*strideUnit))
			builder.WriteString(i.gVsetvli(c.Vl, c.SEW, c.LMUL))
			builder.WriteString(fmt.Sprintf("%s v%d, (a0), s0%s\n", i.Name, vs3, v0t(c.Mask)))
			builder.WriteString("# -------------- TEST END   --------------\n")

			builder.WriteString("mv a4, a0\n")
			// Address each group from a4: the stage2 checks advance a0.
			for nf := 0; nf < nfields; nf++ {
				for a := 0; a < maxStride; a++ {
					group := nf*maxStride + a
					builder.WriteString(fmt.Sprintf("li a5, %d\n", group*i.vlenb()*int(c.LMUL1)))
					builder.WriteString("add a0, a4, a5\n")
					builder.WriteString(i.gLoadDataIntoRegisterGroup(vs3+(nf*int(c.LMUL1)), c.LMUL1, c.SEW))
					builder.WriteString(i.gMagicInsn(vs3+(nf*int(c.LMUL1)), c.LMUL1))
				}
			}
		}

		res = append(res, builder.String())
	}
	return res
}
