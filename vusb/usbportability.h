/* TinyGo replacement for V-USB's usbportability.h.
 *
 * TinyGo ships neither avr-libc nor its headers, so the handful of ATtiny85
 * registers and flash helpers that V-USB needs are defined here.
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#ifndef __usbportability_h_INCLUDED__
#define __usbportability_h_INCLUDED__

#ifndef __AVR_ATtiny85__
#   error "this package only supports the ATtiny85 (use -target=digispark)"
#endif

#ifdef __ASSEMBLER__
#   define VUSB_IO(addr)    addr
#else
#   define VUSB_IO(addr)    (*(volatile unsigned char *)((addr) + 0x20))
#endif

/* I/O space addresses */
#define PCMSK   VUSB_IO(0x15)
#define PINB    VUSB_IO(0x16)
#define DDRB    VUSB_IO(0x17)
#define PORTB   VUSB_IO(0x18)
#define OSCCAL  VUSB_IO(0x31)
#define GIFR    VUSB_IO(0x3a)
#define GIMSK   VUSB_IO(0x3b)
#define SREG    VUSB_IO(0x3f)

/* bits in GIFR and GIMSK */
#define PCIF    5
#define PCIE    5

#ifdef __ASSEMBLER__

#define XL  r26
#define XH  r27
#define YL  r28
#define YH  r29

#else

/* TinyGo places .rodata in RAM on AVR, but keeps .progmem in flash. */
#define PROGMEM __attribute__((section(".progmem.data")))

static inline unsigned char vusb_read_flash(const void *addr)
{
    unsigned char value;
    __asm__ __volatile__("lpm %0, Z" : "=r"(value) : "z"(addr));
    return value;
}
#define USB_READ_FLASH(addr)    vusb_read_flash((const void *)(addr))

static inline void cli(void) { __asm__ __volatile__("cli" ::: "memory"); }
static inline void sei(void) { __asm__ __volatile__("sei" ::: "memory"); }

#endif /* __ASSEMBLER__ */

#define macro   .macro
#define endm    .endm
#define nop2    rjmp    .+0 /* jump to next instruction */

#endif /* __usbportability_h_INCLUDED__ */
