#!/bin/sh
# Azmo OS : le Pi se présente au PC comme une carte réseau USB.
# Deux configurations : RNDIS (Windows, sans pilote grâce aux descripteurs Microsoft)
# et ECM (Mac, Linux). Fichier installé et géré par Azmo OS : ne pas modifier.
set -e
modprobe libcomposite
G=/sys/kernel/config/usb_gadget/azmoos
[ -e "$G/UDC" ] && [ -n "$(cat "$G/UDC")" ] && exit 0
mkdir -p "$G"
cd "$G"
echo 0x1d6b > idVendor    # Linux Foundation
echo 0x0104 > idProduct   # Multifunction Composite Gadget
echo 0x0100 > bcdDevice
echo 0x0200 > bcdUSB
echo 0xEF > bDeviceClass
echo 0x02 > bDeviceSubClass
echo 0x01 > bDeviceProtocol
SERIAL=$(tr -d '\0' < /proc/device-tree/serial-number 2>/dev/null || hostname)
mkdir -p strings/0x409
echo "$SERIAL" > strings/0x409/serialnumber
echo "Azmo OS" > strings/0x409/manufacturer
echo "Azmo OS - partage de connexion" > strings/0x409/product
# Adresses MAC stables : Windows garde le même réseau d'un démarrage à l'autre.
H=$(printf '%s' "$SERIAL" | md5sum | cut -c1-10)
mac() { printf '%s:%s:%s:%s:%s:%s' "$1" "$(echo "$H" | cut -c1-2)" "$(echo "$H" | cut -c3-4)" "$(echo "$H" | cut -c5-6)" "$(echo "$H" | cut -c7-8)" "$2"; }
echo 1 > os_desc/use
echo 0xcd > os_desc/b_vendor_code
echo MSFT100 > os_desc/qw_sign
mkdir -p functions/rndis.usb0 functions/ecm.usb1
echo "$(mac 02 01)" > functions/rndis.usb0/dev_addr
echo "$(mac 06 01)" > functions/rndis.usb0/host_addr
echo "$(mac 02 02)" > functions/ecm.usb1/dev_addr
echo "$(mac 06 02)" > functions/ecm.usb1/host_addr
echo RNDIS > functions/rndis.usb0/os_desc/interface.rndis/compatible_id
echo 5162001 > functions/rndis.usb0/os_desc/interface.rndis/sub_compatible_id
for c in 1 2; do
	mkdir -p configs/c.$c/strings/0x409
	echo 250 > configs/c.$c/MaxPower
done
echo RNDIS > configs/c.1/strings/0x409/configuration
echo ECM > configs/c.2/strings/0x409/configuration
[ -e configs/c.1/rndis.usb0 ] || ln -s functions/rndis.usb0 configs/c.1/
[ -e configs/c.2/ecm.usb1 ] || ln -s functions/ecm.usb1 configs/c.2/
[ -e os_desc/c.1 ] || ln -s configs/c.1 os_desc
ls /sys/class/udc | head -n1 > UDC
