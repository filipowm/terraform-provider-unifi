resource "unifi_setting_netflow" "example" {
  # Export IPFIX (version 10) flows to a collector on the LAN.
  enabled = true
  server  = "192.168.10.230"
  port    = 2055
  version = 10

  # The controller requires at least one network when export is enabled.
  network_ids = [data.unifi_network.lan.id]

  export_frequency = 5
  refresh_rate     = 20

  # Disable sampling to keep one record per flow.
  sampling_mode = "off"

  # Specify the site (optional, defaults to site configured in provider, otherwise "default")
  # site = "default"
}

data "unifi_network" "lan" {
  name = "Main"
}
