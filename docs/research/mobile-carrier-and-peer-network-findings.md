# Mobile carrier and peer-network findings

Last reviewed: 2026-07-29

This note records a product and contract review. It is not legal advice. Carrier terms, local law,
and the exact service model decide the result.

## Main finding

Permission to use mobile data or tether a device does not by itself permit third-party proxy
traffic.

Ordinary retail mobile terms often allow the subscriber's own personal or business use while
banning resale, commercial exploitation, wholesale traffic, automated server use, or rerouting for
other people. A paid Straw peer network on consumer SIMs therefore creates a high risk of carrier
warnings, throttling, lost plan benefits, suspension, or cancellation.

The likely risk by use is:

| Use | Carrier risk |
| --- | --- |
| Subscriber uses a mobile worker only for their own Straw requests | Low to medium; unattended use can still be restricted |
| A company-owned SIM handles only that company's traffic | Medium; confirm it under the business contract |
| A subscriber is paid to carry unrelated customers' traffic | High; likely resale or commercial exploitation |
| A public proxy or opaque raw CONNECT service | Very high; it also raises abuse and investigation risk |

## Carrier evidence

### Australia

- Telstra's mobile terms say customers must not resell or commercially exploit mobile services or
  SIMs, or supply services as a carrier or carriage service provider. The terms allow Telstra to
  restrict, suspend, or cancel service after a breach.
- TPG limits its mobile service to the subscriber's own personal or business use and prohibits
  wholesale use. Some rerouting also needs prior written consent.
- Optus data-only retail offers state that they are not for commercial use and remain subject to
  the Fair Go Policy.

Sources:

- [Telstra mobile terms](https://www.telstra.com.au/content/dam/tcom/personal/consumer-advice/pdf/business-b/mobilegeneral-22122024.pdf)
- [TPG mobile terms](https://www.tpg.com.au/terms_conditions/mobile_terms)
- [Optus data-only plans](https://www.optus.com.au/broadband-nbn/mobile-broadband/sim-only-data-plans/shop)

### International spot check

- AT&T restricts resale and lists server devices, automatic data feeds, automated
  machine-to-machine links, permanent data connections, and some keep-alive use among prohibited or
  restricted uses.
- T-Mobile restricts resale, unattended applications, and automatic data feeds.

Sources:

- [AT&T wireless terms](https://www.att.com/legal/terms.iframes.wirelessCustomerAgreement.html)
- [T-Mobile terms](https://www.t-mobile.com/responsibility/legal/terms-and-conditions)

This is not a full carrier survey. The plan and signed contract matter more than the carrier name.

## Routes that may permit the product

No public Australian consumer plan found in this review clearly permits a paid residential or
mobile proxy service.

The sound route is a negotiated enterprise or wholesale contract that expressly permits:

- third-party HTTP egress;
- commercial bandwidth sharing;
- unattended devices;
- expected request types and data volume;
- payment or other benefits for device owners;
- logging, complaints, and abuse handling.

Possible parties to approach include:

- [Telstra Wholesale mobile services](https://www.telstrawholesale.com.au/products/mobiles.html)
- [Optus Wholesale](https://www.optus.com.au/wholesale/eoi/register-your-interest-eoi)
- [Telstra IoT connectivity](https://www.telstra.com.au/content/dam/tcom/personal/consumer-advice/pdf/consumer/iot-connectivity-service-terms.pdf)

An IoT, machine-to-machine, business, static-IP, or private-APN product does not automatically allow
proxy resale. The carrier must approve the exact use in writing.

## Australian regulatory flag

If Straw supplies telecommunications or internet access to the public over carrier networks, it may
fall within Australian carriage service provider or intermediary rules. The exact result depends on
the service and commercial relationships.

Review before a public launch:

- [ACMA: carriers and carriage service providers](https://www.acma.gov.au/about-carriers-and-carriage-service-providers)
- [Telecommunications Act 1997](https://www.legislation.gov.au/C2004A05145/latest/text)

Obtain Australian telecommunications advice before treating consumer or business SIMs as a public
proxy supply.

## How Bright Data says it sources residential and mobile peers

Bright Data says it sources peer IPs through:

1. Third-party apps that embed Bright SDK.
2. Its own apps, including EarnApp and Bright Rewards.
3. Desktop, mobile, Smart TV, and other opted-in devices.

The stated user flow is:

1. The app presents a separate choice to join the Bright Data network.
2. The user receives a benefit, such as an ad-free app or payment.
3. The user can opt out.
4. When eligible, the peer receives a web request.
5. The peer fetches the target page, so the target sees the peer's public IP.
6. The result returns through Bright Data to its customer.

A device on a home ISP contributes a residential address. A device using 3G, 4G, or 5G contributes
a mobile carrier address. Bright Rewards lets a user enable mobile data and set a monthly GB limit.

Bright Data sources:

- [Residential IP sourcing](https://brightdata.com/trustcenter/sourcing)
- [Bright SDK, consent, and peer sources](https://brightdata.com/trustcenter/bright-sdk-ethical-monetization-data-privacy)
- [P2P proxy operation](https://brightdata.com/solutions/p2p-proxies)
- [EarnApp mobile-data setting](https://help.earnapp.com/hc/en-us/articles/12831649620113-Can-i-use-Mobile-Data-to-generate-earnings)

### Important carrier qualification

Bright Data's own EarnApp agreement says a person cannot use EarnApp when their ISP or mobile
provider agreement prohibits sharing internet traffic, the IP address, or device resources. Bright
Data therefore does not treat its mobile-data option as carrier permission.

Source:

- [EarnApp user agreement](https://earnapp.com/user-agreement)

Bright Data also says that its iOS peer app must remain visible because iOS does not allow it to keep
running in the background:

- [EarnApp iOS foreground note](https://help.earnapp.com/hc/en-us/articles/19067548897425--How-do-I-make-money-with-EarnApp)

## Bright Data controls relevant to Straw

Bright Data does not present the peer network as an unrestricted TCP relay. Its published controls
include:

- customer and use-case checks;
- target-domain and HTTP-method limits;
- network monitoring;
- domain and port blocks;
- HTTP and HTTPS focus;
- abuse investigation;
- the ability to stop traffic.

Basic residential access blocks methods such as `POST`, `PUT`, and `DELETE` until further review.
Bright Data says it can require business verification for broader access.

Sources:

- [Residential network access policy](https://docs.brightdata.com/proxy-networks/residential/network-access)
- [Network security controls](https://docs.brightdata.com/general/security/network-security)
- [Abuse handling](https://brightdata.com/trustcenter/abuse)

## Risks for a Straw peer

- The subscriber pays for data and roaming.
- The carrier may view the use as resale, automated service, or unreasonable use.
- Target sites may block or lower the reputation of the peer's public IP.
- Complaints and legal requests can first point to the subscriber's carrier connection.
- Opaque traffic makes it harder to stop abuse or explain what happened.
- Paying the peer makes the commercial nature of the use clearer.
- Consent to Straw does not amend the subscriber's carrier agreement.

Bright Data itself notes that automated bandwidth-sharing traffic can harm an IP's reputation:

- [EarnApp: why an IP may be blocked](https://help.earnapp.com/hc/en-us/articles/10201052442897--Why-is-my-IP-address-blocked)

## Recommended Straw policy

Before carrier approval:

- limit a mobile node to the subscriber's own Straw deployment;
- keep mobile data off by default;
- require a clear, separate opt-in;
- show byte use and add daily and monthly hard limits;
- warn about plan terms, charges, roaming, and IP reputation;
- allow only public HTTP and HTTPS destinations;
- disable raw CONNECT and other opaque tunnels;
- keep the existing private, metadata, loopback, and special-use address blocks;
- give the user an immediate stop control.

Before third-party or paid traffic:

- obtain written carrier approval for the exact service;
- review Australian CSP and privacy duties;
- verify business customers and approve their use cases;
- restrict domains, methods, ports, and request rates;
- keep enough request attribution data to investigate complaints;
- operate a named abuse contact and fast network-wide kill switch;
- define who pays for excess data, roaming, complaints, and a damaged IP reputation.

Terms in an app and an indemnity from the peer do not replace carrier approval or regulatory work.
