/* Replacement for the timer interrupt of the TinyGo runtime.
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#include "usbdrv.h"

/* Implemented in vusb.go. */
extern void vusbTick(void);

/* The runtime updates its clock from the Timer0 overflow interrupt, with
 * interrupts disabled for about 7us. The driver then misses USB packets, as it
 * must respond within 3us. This handler does the same work, but the "interrupt"
 * attribute (as opposed to "signal") makes it enable interrupts right away.
 *
 * It fires once every 256 timer ticks, whatever the value of OCR0A is. */
__attribute__((interrupt, used)) void __vector_TIMER0_COMPA(void)
{
    vusbTick();
}
