# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{
  bluetooth = [ { driver_modules = [ "btusb" ]; } ];
  cpu = [
    {
      family = 6;
      features = [
        "aes"
        "vmx"
      ];
      model = 140;
      vendor_name = "GenuineIntel";
    }
  ];
  graphics_card = [
    {
      device.value = 9860;
      driver_modules = [ "nvidia" ];
      vendor.hex = "10de";
    }
  ];
  monitor = [ { model = "Panel"; } ];
  network_controller = [
    {
      driver_modules = [ "iwlwifi" ];
      sub_class.name = "WLAN controller";
      unix_device_names = [ "wlp1s0" ];
    }
  ];
  network_interface = [
    {
      sub_class.name = "WLAN";
      unix_device_names = [ "wlp1s0" ];
    }
  ];
  pci = [
    {
      base_class.value = 4;
      bus_type.name = "PCI";
      device.value = 39449;
      revision.value = 1;
      sub_class.value = 128;
      sub_device.value = 20619;
      sub_vendor.value = 6058;
      vendor.value = 32902;
    }
  ];
  usb = [
    {
      bus_type.name = "USB";
      device.value = 187;
      vendor.value = 1118;
    }
  ];
}
