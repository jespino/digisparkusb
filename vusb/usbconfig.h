/* V-USB configuration for the Digispark (ATtiny85, D- on PB3, D+ on PB4).
 *
 * See usbconfig-prototype.h in the V-USB distribution for the meaning of each
 * option: https://github.com/obdev/v-usb
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#ifndef __usbconfig_h_included__
#define __usbconfig_h_included__

/* ---- hardware ---- */
#define USB_CFG_IOPORTNAME      B
#define USB_CFG_DMINUS_BIT      3
#define USB_CFG_DPLUS_BIT       4
#define F_CPU                   16500000L
#define USB_CFG_CLOCK_KHZ       16500
#define USB_CFG_CHECK_CRC       0

/* D+ is not on INT0, so use the pin change interrupt instead. */
#define USB_INTR_CFG            PCMSK
#define USB_INTR_CFG_SET        (1 << USB_CFG_DPLUS_BIT)
#define USB_INTR_CFG_CLR        0
#define USB_INTR_ENABLE         GIMSK
#define USB_INTR_ENABLE_BIT     PCIE
#define USB_INTR_PENDING        GIFR
#define USB_INTR_PENDING_BIT    PCIF
#define USB_INTR_VECTOR         __vector_PCINT0

/* ---- functionality ---- */
#define USB_CFG_HAVE_INTRIN_ENDPOINT        1
#define USB_CFG_HAVE_INTRIN_ENDPOINT3       1   /* only used by cdc */
#define USB_CFG_EP3_NUMBER                  3
#define USB_CFG_IMPLEMENT_HALT              0
#define USB_CFG_SUPPRESS_INTR_CODE          0
#define USB_CFG_INTR_POLL_INTERVAL          10
#define USB_CFG_IS_SELF_POWERED             0
#define USB_CFG_MAX_BUS_POWER               100
#define USB_CFG_IMPLEMENT_FN_WRITE          0
#define USB_CFG_IMPLEMENT_FN_READ           0
#define USB_CFG_IMPLEMENT_FN_WRITEOUT       1   /* only used by cdc */
#define USB_CFG_HAVE_FLOWCONTROL            1   /* only used by cdc */
#define USB_CFG_DRIVER_FLASH_PAGE           0
#define USB_CFG_LONG_TRANSFERS              0
#define USB_COUNT_SOF                       0
#define USB_CFG_CHECK_DATA_TOGGLING         0
#define USB_CFG_HAVE_MEASURE_FRAME_LENGTH   1
#define USB_USE_FAST_CRC                    0

/* The oscillator is calibrated against the USB frame clock after each reset. */
#ifndef __ASSEMBLER__
extern void vusbResetHook(unsigned char isReset);
#endif
#define USB_RESET_HOOK(isReset)     vusbResetHook(isReset)

/* ---- identity ----
 * All descriptors that depend on the device are defined by the package that
 * implements the device class, see descriptors.c. The values below are only
 * here because usbdrv.c expects them. */
#define USB_CFG_VENDOR_ID           0xc0, 0x16
#define USB_CFG_DEVICE_ID           0xdf, 0x05
#define USB_CFG_DEVICE_VERSION      0x00, 0x01
#define USB_CFG_VENDOR_NAME         'd','i','g','i','s','t','u','m','p','.','c','o','m'
#define USB_CFG_VENDOR_NAME_LEN     13
#define USB_CFG_DEVICE_CLASS        0
#define USB_CFG_DEVICE_SUBCLASS     0
#define USB_CFG_INTERFACE_CLASS     3
#define USB_CFG_INTERFACE_SUBCLASS  0
#define USB_CFG_INTERFACE_PROTOCOL  0

#define USB_CFG_DESCR_PROPS_DEVICE                  USB_PROP_IS_DYNAMIC
#define USB_CFG_DESCR_PROPS_CONFIGURATION           USB_PROP_IS_DYNAMIC
#define USB_CFG_DESCR_PROPS_STRINGS                 0
#define USB_CFG_DESCR_PROPS_STRING_0                0
#define USB_CFG_DESCR_PROPS_STRING_VENDOR           0
#define USB_CFG_DESCR_PROPS_STRING_PRODUCT          USB_PROP_IS_DYNAMIC
#define USB_CFG_DESCR_PROPS_STRING_SERIAL_NUMBER    0
#define USB_CFG_DESCR_PROPS_HID                     USB_PROP_IS_DYNAMIC
#define USB_CFG_DESCR_PROPS_HID_REPORT              USB_PROP_IS_DYNAMIC
#define USB_CFG_DESCR_PROPS_UNKNOWN                 0

#endif /* __usbconfig_h_included__ */
