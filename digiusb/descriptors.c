/* USB descriptors of the DigiUSB device. Identical to those of the Digistump
 * DigiUSB library, so existing host software recognizes the device.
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
    0xdf, 0x05, /* idProduct: 0x05df, shared ID for HID devices */
    0x00, 0x01, /* bcdDevice: 1.0 */
    1, 2, 0,    /* strings: manufacturer, product, serial number */
    1,          /* bNumConfigurations */
};

FLASH const unsigned char vusbReportDescriptor[] = {
    0x06, 0x00, 0xff,   /* USAGE_PAGE (Vendor Defined) */
    0x09, 0x01,         /* USAGE (Vendor Usage 1) */
    0xa1, 0x01,         /* COLLECTION (Application) */
    0x15, 0x00,         /*   LOGICAL_MINIMUM (0) */
    0x26, 0xff, 0x00,   /*   LOGICAL_MAXIMUM (255) */
    0x75, 0x08,         /*   REPORT_SIZE (8) */
    0x95, 0x01,         /*   REPORT_COUNT (1) */
    0x09, 0x00,         /*   USAGE (Undefined) */
    0xb2, 0x02, 0x01,   /*   FEATURE (Data,Var,Abs,Buf) */
    0xc0,               /* END_COLLECTION */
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
    16, 3, 'D',0, 'i',0, 'g',0, 'i',0, 'U',0, 'S',0, 'B',0,
};
