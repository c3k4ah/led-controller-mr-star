import asyncio
from bleak import BleakClient

ADDRESS = "80:AC:C8:68:E7:34"  # BLE LED MAC
CHAR_UUID = "0000fff3-0000-1000-8000-00805f9b34fb"

DELAY = 0.15
MAX_LEN = 8

async def send(client, payload, response):
    try:
        await client.write_gatt_char(
            CHAR_UUID,
            payload,
            response=response
        )
        print(
            ("RESP " if response else "NORESP "),
            list(payload) if len(payload) <= 8 else payload
        )
    except Exception as e:
        print("ERROR:", e)

async def main():
    async with BleakClient(ADDRESS) as client:
        if not client.is_connected:
            print("NOT CONNECTED")
            return

        print("CONNECTED")

        for response in [True, False]:
            for length in range(1, MAX_LEN + 1):

                buffer = bytearray(length)

                for index in range(length):
                    for value in range(256):
                        buffer[index] = value

                        # Raw binary
                        await send(client, bytes(buffer), response)
                        await asyncio.sleep(DELAY)

                        # ASCII hex representation
                        ascii_payload = bytes(
                            ''.join(f"{b:02X}" for b in buffer),
                            "ascii"
                        )
                        await send(client, ascii_payload, response)
                        await asyncio.sleep(DELAY)

                    buffer[index] = 0x00

        print("BRUTE FORCE FINISHED")

asyncio.run(main())