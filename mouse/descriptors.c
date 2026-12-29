/* USB descriptors of the mouse, based on the Digistump DigiMouse library.
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#define FLASH __attribute__((section(".progmem.data"), used))

FLASH const unsigned char vusbDeviceDescriptor[] = {
    18,         /* bLength */
    1,          /* bDescriptorType: device */
    0x10, 0x01, /* bcdUSB: 1.1 */
    0, 0, 0,    /* class, subclass, protocol: defined by the interface */
    8,          /* bMaxPacketSize0 */
    0xc0, 0x16, /* idVendor: 0x16c0 */
    0xda, 0x27, /* idProduct: 0x27da, shared ID for mice */
    0x00, 0x01, /* bcdDevice: 1.0 */
    1, 2, 0,    /* strings: manufacturer, product, serial number */
    1,          /* bNumConfigurations */
};

FLASH const unsigned char vusbReportDescriptor[] = {
    0x05, 0x01,     /* USAGE_PAGE (Generic Desktop) */
    0x09, 0x02,     /* USAGE (Mouse) */
    0xa1, 0x01,     /* COLLECTION (Application) */
    0x09, 0x01,     /*   USAGE (Pointer) */
    0xa1, 0x00,     /*   COLLECTION (Physical) */
    0x05, 0x09,     /*     USAGE_PAGE (Button) */
    0x19, 0x01,     /*     USAGE_MINIMUM (Button 1) */
    0x29, 0x03,     /*     USAGE_MAXIMUM (Button 3) */
    0x15, 0x00,     /*     LOGICAL_MINIMUM (0) */
    0x25, 0x01,     /*     LOGICAL_MAXIMUM (1) */
    0x95, 0x03,     /*     REPORT_COUNT (3) */
    0x75, 0x01,     /*     REPORT_SIZE (1) */
    0x81, 0x02,     /*     INPUT (Data,Var,Abs) */
    0x95, 0x01,     /*     REPORT_COUNT (1) */
    0x75, 0x05,     /*     REPORT_SIZE (5) */
    0x81, 0x01,     /*     INPUT (Const) */
    0x05, 0x01,     /*     USAGE_PAGE (Generic Desktop) */
    0x09, 0x30,     /*     USAGE (X) */
    0x09, 0x31,     /*     USAGE (Y) */
    0x09, 0x38,     /*     USAGE (Wheel) */
    0x15, 0x81,     /*     LOGICAL_MINIMUM (-127) */
    0x25, 0x7f,     /*     LOGICAL_MAXIMUM (127) */
    0x75, 0x08,     /*     REPORT_SIZE (8) */
    0x95, 0x03,     /*     REPORT_COUNT (3) */
    0x81, 0x06,     /*     INPUT (Data,Var,Rel) */
    0xc0,           /*   END_COLLECTION */
    0xc0,           /* END_COLLECTION */
};

FLASH const unsigned char vusbConfigDescriptor[] = {
    9,          /* bLength */
    2,          /* bDescriptorType: configuration */
    34, 0,      /* wTotalLength */
    1,          /* bNumInterfaces */
    1,          /* bConfigurationValue */
    0,          /* iConfiguration */
    0x80,       /* bmAttributes: bus powered */
    50,         /* bMaxPower: 100mA */

    9,          /* bLength */
    4,          /* bDescriptorType: interface */
    0, 0,       /* bInterfaceNumber, bAlternateSetting */
    1,          /* bNumEndpoints */
    3, 0, 0,    /* class HID, no subclass, no protocol */
    0,          /* iInterface */

    9,          /* bLength */
    0x21,       /* bDescriptorType: HID */
    0x01, 0x01, /* bcdHID */
    0,          /* bCountryCode */
    1,          /* bNumDescriptors */
    0x22,       /* bDescriptorType: report */
    sizeof(vusbReportDescriptor), 0,

    7,          /* bLength */
    5,          /* bDescriptorType: endpoint */
    0x81,       /* bEndpointAddress: IN 1 */
    3,          /* bmAttributes: interrupt */
    8, 0,       /* wMaxPacketSize */
    10,         /* bInterval: 10ms */
};

FLASH const unsigned char vusbProductString[] = {
    20, 3, 'D',0, 'i',0, 'g',0, 'i',0, 'M',0, 'o',0, 'u',0, 's',0, 'e',0,
};
