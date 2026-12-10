/* Coral NPU highmem sim: ITCM 0x0 (1 MB, code and read-only data; the LSU can read it),
 * DTCM 0x100000 (1 MB, data). */
OUTPUT_ARCH( "riscv" )
ENTRY(rvtest_entry_point)
MEMORY
{
  itcm (rx) : ORIGIN = 0x00000000, LENGTH = 0x00100000
  dtcm (rw) : ORIGIN = 0x00100000, LENGTH = 0x00100000
}
SECTIONS
{
  .text.init 0x0 : { *(.text.init) } > itcm
  .text . : { *(.text) *(.text.*) *(.rodata) *(.rodata.*) } > itcm
  .data 0x00100000 : { *(.data) *(.data.*) *(.sdata) *(.sdata.*) } > dtcm
  .bss . : { *(.bss) *(.bss.*) *(.sbss) *(.sbss.*) } > dtcm
  _end = .;
}
