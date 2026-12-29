/* USB descriptors of the serial port, based on the Digistump DigiCDC library.
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#define FLASH __attribute__((section(".progmem.data"), used))

FLASH const unsigned char vusbDeviceDescriptor[] = {
    18,         /* bLength */
    1,          /* bDescriptorType: device */
    0x10, 0x01, /* bcdUSB: 1.1 */
    2, 0, 0,    /* class CDC, no subclass, no protocol */
    8,          /* bMaxPacketSize0 */
    0xd0, 0x16, /* idVendor: 0x16d0 */
    0x7e, 0x08, /* idProduct: 0x087e, Digispark serial port */
    0x00, 0x01, /* bcdDevice: 1.0 */
    1, 2, 0,    /* strings: manufacturer, product, serial number */
    1,          /* bNumConfigurations */
};

/* The USB specification doesn't allow bulk endpoints in low-speed devices, but
 * the CDC drivers of most operating systems expect them. Linux treats them as
 * interrupt endpoints. */
FLASH const unsigned char vusbConfigDescriptor[] = {
    9,          /* bLength */
    2,          /* bDescriptorType: configuration */
    67, 0,      /* wTotalLength */
    2,          /* bNumInterfaces */
    1,          /* bConfigurationValue */
    0,          /* iConfiguration */
    0x80,       /* bmAttributes: bus powered */
    50,         /* bMaxPower: 100mA */

    9,          /* bLength */
    4,          /* bDescriptorType: interface */
    0, 0,       /* bInterfaceNumber, bAlternateSetting */
    1,          /* bNumEndpoints */
    2, 2, 0,    /* class CDC, abstract control model, no protocol: this is not
                   a modem, so tell the host not to look for one */
    0,          /* iInterface */

    5, 0x24, 0, /* CDC header */
    0x10, 0x01, /* bcdCDC: 1.1 */

    4, 0x24, 2, /* CDC abstract control management */
    2,          /* supports line coding and control line state requests */

    5, 0x24, 6, /* CDC union */
    0, 1,       /* control interface, data interface */

    5, 0x24, 1, /* CDC call management */
    0, 1,       /* none, data interface */

    7,          /* bLength */
    5,          /* bDescriptorType: endpoint */
    0x83,       /* bEndpointAddress: IN 3 */
    3,          /* bmAttributes: interrupt */
    8, 0,       /* wMaxPacketSize */
    255,        /* bInterval: 255ms */

    9,          /* bLength */
    4,          /* bDescriptorType: interface */
    1, 0,       /* bInterfaceNumber, bAlternateSetting */
    2,          /* bNumEndpoints */
    10, 0, 0,   /* class CDC data, no subclass, no protocol */
    0,          /* iInterface */

    7,          /* bLength */
    5,          /* bDescriptorType: endpoint */
    0x01,       /* bEndpointAddress: OUT 1 */
    2,          /* bmAttributes: bulk */
    8, 0,       /* wMaxPacketSize */
    0,          /* bInterval */

    7,          /* bLength */
    5,          /* bDescriptorType: endpoint */
    0x81,       /* bEndpointAddress: IN 1 */
    2,          /* bmAttributes: bulk */
    8, 0,       /* wMaxPacketSize */
    0,          /* bInterval */
};

FLASH const unsigned char vusbProductString[] = {
    34, 3, 'D',0, 'i',0, 'g',0, 'i',0, 's',0, 'p',0, 'a',0, 'r',0, 'k',0,
    ' ',0, 'S',0, 'e',0, 'r',0, 'i',0, 'a',0, 'l',0,
};

/* The reply to GET_LINE_CODING: 115200 baud, 1 stop bit, no parity, 8 data
 * bits. The settings don't have any effect, so changes are ignored. */
FLASH const unsigned char cdcLineCoding[] = {
    0x00, 0xc2, 0x01, 0x00, 0, 0, 8,
};
