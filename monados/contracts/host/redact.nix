# SPDX-FileCopyrightText: 2026 Andrea Zorzi
#
# SPDX-License-Identifier: AGPL-3.0-or-later

{ report }:
let
  public = setOf [
    "Colors"
    "access"
    "active"
    "address_sizes"
    "all"
    "apm_info"
    "architecture"
    "attached_to"
    "auth_modes"
    "bandwidth"
    "base"
    "base_class"
    "bios"
    "bios_flags"
    "bit_rates"
    "bits"
    "block_device"
    "bluetooth"
    "bogo"
    "braille"
    "bridge"
    "broken"
    "bugs"
    "bus"
    "bus_type"
    "buttons"
    "bytes_per_line"
    "c15"
    "c16"
    "c24"
    "c32"
    "c8"
    "cache"
    "cache_alignment"
    "camera"
    "card"
    "cdrom"
    "channels"
    "chip_card"
    "class_list"
    "clflush_size"
    "clock"
    "color_bits"
    "command"
    "compat_device"
    "compat_vendor"
    "conf"
    "connected"
    "cores"
    "cpu"
    "cpuid_level"
    "csn"
    "cylinders"
    "dac_speed"
    "db_entry_0"
    "db_entry_1"
    "detail"
    "device"
    "device_class"
    "device_protocol"
    "device_subclass"
    "disk"
    "disp"
    "driver"
    "driver_info"
    "driver_module"
    "driver_modules"
    "drivers"
    "dsl_adapter"
    "dvb_card"
    "enabled"
    "enc_modes"
    "extensions"
    "family"
    "features"
    "fingerprint"
    "firewire"
    "firewire_controller"
    "first_interface"
    "flags"
    "floppy"
    "form_factor"
    "fpu"
    "fpu_exception"
    "frame_buffer"
    "frequencies"
    "function"
    "function_class"
    "function_protocol"
    "function_subclass"
    "generation"
    "geo_type"
    "gpm"
    "graphics_card"
    "handshake"
    "hardware"
    "header_type"
    "heads"
    "height"
    "height_millimetres"
    "hex"
    "horizontal_flag"
    "horizontal_sync"
    "horizontal_sync_timings"
    "hotplug"
    "hotplug_controller"
    "hotplug_slot"
    "hub"
    "i4l_name"
    "i4l_sub_type"
    "i4l_type"
    "ide"
    "index"
    "init_1"
    "init_2"
    "interface_alternate_setting"
    "interface_association"
    "interface_class"
    "interface_count"
    "interface_number"
    "interface_protocol"
    "interface_subclass"
    "interlaced"
    "isapnp"
    "isdn_adapter"
    "joystick"
    "keyboard"
    "keymap"
    "label"
    "language"
    "lba_support"
    "length"
    "log_devs"
    "low_memory_size"
    "major"
    "manual"
    "manufacture_week"
    "manufacture_year"
    "max"
    "memory"
    "min"
    "minor"
    "mmc_controller"
    "mode"
    "model"
    "model_name"
    "modem"
    "modprobe"
    "module_alias"
    "module_args"
    "monitor"
    "mouse"
    "name"
    "names"
    "network_controller"
    "network_interface"
    "none"
    "number"
    "nvme"
    "option"
    "options"
    "page_size"
    "parity"
    "partition"
    "pci"
    "pci_interface"
    "pcmcia"
    "pcmcia_controller"
    "physical"
    "physical_id"
    "platform"
    "platform_size"
    "pnp"
    "pnp_id"
    "power_management"
    "pppoe"
    "prefetch"
    "printer"
    "priority"
    "prog_if"
    "range"
    "raw"
    "redasd"
    "res_len"
    "resource"
    "resources"
    "revision"
    "scanner"
    "script"
    "scsi"
    "secondary_bus"
    "sectors"
    "server"
    "siblings"
    "size"
    "slot"
    "smbios_version"
    "sound"
    "speed"
    "start"
    "stepping"
    "stop_bits"
    "storage_controller"
    "sub_class"
    "sub_device"
    "sub_vendor"
    "sub_version"
    "supported"
    "supports_3d"
    "sync_end"
    "sync_start"
    "sysfs_bus_id"
    "sysfs_device_link"
    "sysfs_id"
    "sysfs_iommu_group_id"
    "system"
    "system_type"
    "tape"
    "tlb_size"
    "total"
    "triggered"
    "tv_card"
    "type"
    "uefi"
    "unit"
    "units"
    "unix_device_names"
    "unknown"
    "usb"
    "usb_controller"
    "used"
    "value"
    "value_1"
    "value_2"
    "vbe_info"
    "vendor"
    "vendor_name"
    "version"
    "vertical_flag"
    "vertical_frequency"
    "vertical_sync"
    "vertical_sync_timings"
    "vesa_bios"
    "video_memory"
    "virtual"
    "virtualisation"
    "wheels"
    "width"
    "width_millimetres"
    "wlan_card"
    "write_protect"
    "xf86"
    "xf86_version"
    "xkb_layout"
    "xkb_model"
    "xkb_rules"
    "zip"
  ];

  private = setOf [
    "address"
    "card_regs"
    "controller_id"
    "fcp_lun"
    "fcp_lun_ok"
    "ldev_regs"
    "parent_udi"
    "path"
    "port_id"
    "port_id_ok"
    "rom_id"
    "serial"
    "smbios"
    "swap"
    "udi"
    "unix_device_name2"
    "usb_guid"
    "wwpn"
    "wwpn_ok"
  ];

  setOf =
    names:
    builtins.listToAttrs (
      map (name: {
        inherit name;
        value = null;
      }) names
    );

  identifies =
    value:
    builtins.isString value
    && builtins.match "/dev/.*|.*(en|wl|ww)x[0-9a-f]{12}.*" value != null;

  named = [
    "IDE"
    "NVME"
    "PCI"
    "Virtio"
  ];

  isBehindUsb =
    device:
    builtins.match ".*/usb[0-9]+/.*" (device.sysfs_device_link or "") != null;

  namesItself =
    value:
    (value ? bus_type || value ? device || value ? vendor)
    && (!builtins.elem (value.bus_type.name or null) named || isBehindUsb value);

  withoutItsNames =
    device:
    let
      parts = builtins.intersectAttrs (setOf [
        "detail"
        "device"
        "sub_device"
        "sub_vendor"
        "vendor"
      ]) device;
      texts = builtins.filter (name: !builtins.isAttrs parts.${name}) (
        builtins.attrNames parts
      );
    in
    removeAttrs device ([ "model" ] ++ texts)
    // builtins.mapAttrs (_: part: removeAttrs part [ "name" ]) (
      removeAttrs parts texts
    );

  redact =
    value:
    if builtins.isAttrs value then
      let
        judged = builtins.intersectAttrs public value;
        known = if namesItself judged then withoutItsNames judged else judged;
      in
      builtins.mapAttrs (_: redact) (
        removeAttrs known (
          builtins.filter (name: identifies known.${name}) (builtins.attrNames known)
        )
      )
    else if builtins.isList value then
      map redact (builtins.filter (item: !identifies item) value)
    else
      value;

  unknownIn =
    value:
    if builtins.isAttrs value then
      builtins.attrNames (removeAttrs value (builtins.attrNames (public // private)))
      ++ builtins.concatMap unknownIn (
        builtins.attrValues (builtins.intersectAttrs public value)
      )
    else if builtins.isList value then
      builtins.concatMap unknownIn value
    else
      [ ];

  full = builtins.fromJSON report;

  unknown = builtins.attrNames (setOf (unknownIn full));

  say =
    if unknown == [ ] then
      value: value
    else
      builtins.warn "Left out of the report, because contracts/host/redact.nix does not know them: ${builtins.concatStringsSep ", " unknown}. Judge each there.";
in
{
  inherit unknown;
  public = say (redact full);
}
