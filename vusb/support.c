/* Glue between the V-USB core and the device class packages.
 *
 * The oscillator calibration is based on libs-device/osccal.c from V-USB,
 * (c) 2008 by OBJECTIVE DEVELOPMENT Software GmbH.
 *
 * License: GNU GPL v2 or GNU GPL v3 (see LICENSE)
 */
#include "usbdrv.h"

/* Defined, in flash, by the package that implements the device class. */
extern const unsigned char vusbDeviceDescriptor[];
extern const unsigned char vusbConfigDescriptor[];
extern const unsigned char vusbProductString[];

/* Only defined for HID devices. */
extern const unsigned char vusbReportDescriptor[] __attribute__((weak));

/* Offsets in the configuration descriptor of a device with one HID interface. */
#define CONFIG_TOTAL_LENGTH     2
#define CONFIG_HID              18
#define CONFIG_HID_REPORT_LEN   25

static unsigned char isHID(void)
{
    return USB_READ_FLASH(vusbConfigDescriptor + CONFIG_HID + 1) == USBDESCR_HID;
}

/* Descriptors carry their own length, so there is no need to store it again. */
usbMsgLen_t usbFunctionDescriptor(usbRequest_t *rq)
{
    const unsigned char *descriptor;
    const unsigned char *length;

    switch(rq->wValue.bytes[1]){
    case USBDESCR_DEVICE:
        descriptor = length = vusbDeviceDescriptor;
        break;
    case USBDESCR_CONFIG:
        descriptor = vusbConfigDescriptor;
        length = descriptor + CONFIG_TOTAL_LENGTH;
        break;
    case USBDESCR_STRING:   /* only called for the product string */
        descriptor = length = vusbProductString;
        break;
    case USBDESCR_HID:
        if(!isHID())
            return 0;
        descriptor = length = vusbConfigDescriptor + CONFIG_HID;
        break;
    default:                /* USBDESCR_HID_REPORT */
        if(!isHID())
            return 0;
        descriptor = vusbReportDescriptor;
        length = vusbConfigDescriptor + CONFIG_HID_REPORT_LEN;
        break;
    }
    usbMsgPtr = (usbMsgPtr_t)descriptor;
    return USB_READ_FLASH(length);
}

/* Length of a 1ms USB frame in units of 7 CPU cycles, as returned by
 * usbMeasureFrameLength(), when running at exactly F_CPU. */
#define TARGET_FRAME_LENGTH ((int)(1499 * (double)F_CPU / 10.5e6 + 0.5))

/* Tune the RC oscillator to 16.5MHz: first a binary search over OSCCAL, then
 * pick the best value in its direct neighborhood. Interrupts must be off. */
static void calibrateOscillator(void)
{
    unsigned char step = 128;
    unsigned char trial = 0;
    unsigned char best;
    unsigned char i;
    int deviation;
    int bestDeviation = 0x7fff;

    do{
        OSCCAL = trial + step;
        if((int)usbMeasureFrameLength() < TARGET_FRAME_LENGTH)
            trial += step;
        step >>= 1;
    }while(step > 0);

    best = trial;
    trial--;
    for(i = 0; i < 3; i++){
        OSCCAL = trial;
        deviation = (int)usbMeasureFrameLength() - TARGET_FRAME_LENGTH;
        if(deviation < 0)
            deviation = -deviation;
        if(deviation < bestDeviation){
            bestDeviation = deviation;
            best = trial;
        }
        trial++;
    }
    OSCCAL = best;
}

/* Called from usbPoll() at the start and at the end of a USB reset. */
void vusbResetHook(unsigned char isReset)
{
    if(!isReset){
        cli();
        calibrateOscillator();
        sei();
    }
}

/* Called when data is received on an OUT endpoint. Devices that have one
 * override this function. */
__attribute__((weak)) void usbFunctionWriteOut(uchar *data, uchar len)
{
    (void)data;
    (void)len;
}

/* Use data in flash, instead of RAM, as the reply to a control request. */
void vusbReplyFlash(const unsigned char *data)
{
    usbMsgPtr = (usbMsgPtr_t)data;
    usbMsgFlags = USB_FLG_MSGPTR_IS_ROM;
}

void vusbPauseReceive(void)
{
    usbDisableAllRequests();
}

void vusbResumeReceive(void)
{
    if(usbAllRequestsAreDisabled())
        usbEnableAllRequests();
}

unsigned char vusbInterrupt3IsReady(void)
{
    return usbInterruptIsReady3() ? 1 : 0;
}

void vusbInit(void)
{
    usbInit();
}

void vusbDisconnect(void)
{
    usbDeviceDisconnect();
}

void vusbConnect(void)
{
    usbDeviceConnect();
}

unsigned char vusbInterruptIsReady(void)
{
    return usbInterruptIsReady() ? 1 : 0;
}
