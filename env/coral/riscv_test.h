// Coral NPU machine-mode environment for riscv-vector-tests.
// Pass: mpause (0x08000073) halts the core and the simulator exits 0.
// Fail, or any trap: ebreak, which Coral reports as a fault.
#ifndef _ENV_CORAL_H
#define _ENV_CORAL_H

#include "../riscv-test-env/encoding.h"

#define TESTNUM gp

#define RVTEST_VECTOR_ENABLE                                            \
  li a0, (MSTATUS_VS & (MSTATUS_VS >> 1)) |                             \
         (MSTATUS_FS & (MSTATUS_FS >> 1));                              \
  csrs mstatus, a0;                                                     \
  csrwi fcsr, 0;                                                        \
  csrwi vxrm, 0; csrwi vxsat, 0;

#define RVTEST_ZVE32X_ENABLE                                            \
  li a0, MSTATUS_VS & (MSTATUS_VS >> 1);                                \
  csrs mstatus, a0;                                                     \
  csrwi vxrm, 0; csrwi vxsat, 0;

#define RVTEST_RV32UV  .macro init; RVTEST_VECTOR_ENABLE; .endm
#define RVTEST_RV32UVX .macro init; RVTEST_ZVE32X_ENABLE; .endm

#define RVTEST_CODE_BEGIN                                               \
        .section .text.init;                                            \
        .align  6;                                                      \
        .globl _start;                                                  \
        .globl rvtest_entry_point;                                      \
rvtest_entry_point:                                                     \
_start:                                                                 \
        la t0, coral_trap;                                              \
        csrw mtvec, t0;                                                 \
        li TESTNUM, 0;                                                  \
        init;                                                           \
        j coral_test_start;                                             \
        .align 2;                                                       \
coral_trap:                                                             \
        ebreak;                                                         \
coral_test_start:

#define RVTEST_CODE_END                                                 \
        unimp

#define RVTEST_PASS                                                     \
        fence;                                                          \
        li TESTNUM, 1;                                                  \
        .word 0x08000073;                                               \
1:      j 1b;

#define RVTEST_FAIL                                                     \
        fence;                                                          \
        ebreak;                                                         \
1:      j 1b;

#define RVTEST_DATA_BEGIN .align 4; .global begin_signature; begin_signature:
#define RVTEST_DATA_END   .align 4; .global end_signature; end_signature:

#endif
