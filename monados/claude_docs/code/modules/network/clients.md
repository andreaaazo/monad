<!--
SPDX-FileCopyrightText: 2026 Andrea Zorzi

SPDX-License-Identifier: AGPL-3.0-or-later
-->

# Network: who gets an answer

`clients.nix`, the part of `claude_docs/code/modules/network.md` on who the machine answers
(ADR 0100). Its VM tests: this slice's and SSH's (`claude_docs/code/modules/ssh.md`).

## How it works

- `monad.network.clients` has no default: `wired` on the server, `anywhere` in the cloud
  and on the workstation, which opens no port. With `anywhere` the file sets nothing.
- With `wired`, one chain of nftables, before the firewall, drops each new packet that came by a
  card that is not wired, or whose source has only the default route. So it covers a ping and
  every port, also one opened later.
- What it never drops: the loopback, the answers to what the machine asked, and the messages IPv6
  needs to find a neighbour, which conntrack does not track. The console has no network.
- The wired cards are the group 1 of the kernel, given by networkd to each card it configures as
  wired: a tunnel or a bridge stays in group 0.
- With `wired` the Wi-Fi is off (`wifi.nix`): its default route would go to the main table, where
  the whole Internet would then look near, also by the cable (trial, any card with such a route).
- The question is a lookup (`fib`) marked 1. A rule of networkd (`ip rule`, 32767) sends each
  packet without that mark to table 100, where the default route is; the question stops at the
  main table, where only the networks of the cards are.
- The default route is not in the main table and ignored by its length, because Linux copies a
  route for one address when "Packet Too Big" arrives (`net/ipv6/route.c`), and any host the
  machine spoke to can send one. The copy stays in the table of its route.
- Refused, since each would write a far network in the main table: routes from DHCP and from
  IPv6 announcements, redirects, the routes to DNS and NTP.
- With the rule of networkd gone, the machine has no way out and near clients still enter.

## The owner near the machine

Never locked out; each line is a step of the VM test.

- Two cables in one network: in by each. So the question does not name the card: Linux looks at
  one route of a network, and the other cable would be silent.
- One cable in any card, also moved while it runs, and two cables in two networks.
- After forged "Packet Too Big" messages about the PC of the owner itself, IPv4 and IPv6.
- After a switch that changes the firewall, and one from `anywhere` to `wired`; by IPv6
  within a second, when its routes come back (trial).
- With the cable out: the console asks name and password.
- With no router, so no address given: from a PC on the same cable, `ping ff02::1%<card>` shows
  the server, and `ssh <person>@<fe80 address>%<card>` enters.

## Who feigns an address of the house

- By a card that is not wired: no answer, even from an address of a wired network (VM test).
- By a cable of the same network, or through the router: as any PC of the house. A router drops
  such packets from outside; here nothing can tell them.
- By another wired network of the same server: the packet passes, but each answer leaves by the
  true network, to the true owner of the address, and nothing comes back to who feigns it (VM
  test). So no connection opens, and no limit of sshd counts it. Who is there may enter with their
  own address.
- So a service that acts on one UDP packet, with no answer, is not protected there. None does
  today: with chrony, resolved and DHCPv6 on, `ss` shows off the loopback only TCP 22 and
  UDP 546, the DHCPv6 client. It opens when the router asks for DHCPv6, one for each card, and
  drops what lacks the number of its own request (`sd-dhcp6-client.c`).

## Open points

- A router that shows who comes from outside under its own address, as some do for a port they
  forward: near, for the machine. The router must forward no port.
- A router that marks no IPv6 network as on the cable: IPv6 answers only link-local addresses
  (`networkd-ndisc.c`, read).
- A slice that gives a card a default route in the main table, as a VPN, opens the server to the
  Internet by the cable: it sends that route to table 100.
- A port of a container is forwarded, unseen by this chain: no server runs one.
- A default route given only by DHCP option 121 is refused too: no way out, and near clients
  still enter (read).
- Not tested: a real router or card.
