# eebus-go

[![Go Reference](https://pkg.go.dev/badge/github.com/evcc-io/eebus-go.svg)](https://pkg.go.dev/github.com/evcc-io/eebus-go)

> [!NOTE]
> This is the [evcc-io](https://github.com/evcc-io) fork of [enbility/eebus-go](https://github.com/enbility/eebus-go). It is meant as a permanent replacement for the enbility library and is maintained by evcc-io for quicker development, bug fixes and more features. Use `go get github.com/evcc-io/eebus-go` to add it to your project.
>
> Many thanks to [enbility](https://github.com/enbility) for creating the original library.

## Changes compared to enbility/eebus-go

### Additional use cases

HVAC use cases for the configuration, monitoring or visualization appliance, e.g. a CEM, which reads and controls DHW circuits, heating circuits, rooms and outdoor temperature sensors of heat pumps and other HVAC devices:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Configuration of DHW System Function (CDSF) | `usecases/ca/cdsf` | DHW Circuit | read the operation modes and the current mode, write the operation mode, start and stop a one-time DHW charge |
| Configuration of DHW Temperature (CDT) | `usecases/ca/cdt` | DHW Circuit | read the DHW temperature setpoints and their constraints, write a setpoint |
| Configuration of Room Heating System Function (CRHSF) | `usecases/ca/crhsf` | HVAC Room | read the operation modes and the current mode, write the operation mode |
| Configuration of Room Cooling System Function (CRCSF) | `usecases/ca/crcsf` | HVAC Room | read the operation modes and the current mode, write the operation mode |
| Configuration of Room Heating Temperature (CRHT) | `usecases/ca/crht` | HVAC Room | read the temperature setpoints and their constraints, write a setpoint |
| Configuration of Room Cooling Temperature (CRCT) | `usecases/ca/crct` | HVAC Room | read the temperature setpoints and their constraints, write a setpoint |
| Monitoring of DHW System Function (MDSF) | `usecases/ma/mdsf` | DHW Circuit | read the operation modes, the current mode and the overrun status |
| Monitoring of Room Heating System Function (MRHSF) | `usecases/ma/mrhsf` | HVAC Room | read the operation modes and the current mode |
| Monitoring of Room Cooling System Function (MRCSF) | `usecases/ma/mrcsf` | HVAC Room | read the operation modes and the current mode |
| Monitoring of Room Temperature (MRT) | `usecases/ma/mrt` | HVAC Room | read the room temperature |
| Monitoring of Outdoor Temperature (MOT) | `usecases/ma/mot` | Outdoor Temperature Sensor | read the outdoor temperature |
| Node Identification (NID) | `usecases/va/nid` | Identifiable Node | read the manufacturer data (device name, brand, serial number, vendor, device code, node identification) |
| Visualization of Heating Area Name (VHAN) | `usecases/va/vhan` | Heating Circuit, Heating Zone, HVAC Room | read the heating area name |

Writes follow the specification: an operation mode is only written when the remote device marks it changeable. `features/client` adds the `Hvac` and `Setpoint` client features used by these use cases and user data support to the `DeviceClassification` client feature.

Inverter use cases for the monitoring appliance:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Monitoring of PV String (MPS) | `usecases/ma/mps` | PV String | read the DC power, current, voltage and energy, the insulation resistance, tilt, azimuth and internal temperature |

E-Mobility use cases for the Energy Broker, e.g. a CEM:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| EV Charging Summary (EVCS) | `usecases/cem/evcs` | EVSE | report a charging summary request, write the charged energy, its cost and the grid and self-produced shares |

`features/client` adds the `Bill` client feature used by this use case.

Grid use case for the CEM, which informs an Energy Broker or Transmission Broker:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Power Demand Forecast (PODF) | `usecases/cem/podf` | Energy Broker, Transmission Broker | provide the building's active power forecast and its contractual consumption and production nominal max |

`features/server` adds the `TimeSeries` server feature used by this use case.

Battery use case for the CEM, which controls the battery of an inverter:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Control of Battery (COB) | `usecases/cem/cob` | Inverter | read and write the battery AC/DC and PCC power setpoints, the max (dis)charge powers, the active control mode, the failsafe setpoints and failsafe duration minimum, read the default powers, heartbeat |

Inverter use cases for the monitoring appliance, e.g. a CEM, which reads the data of a battery behind a hybrid or battery inverter:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Monitoring of Battery (MOB) | `usecases/ma/mob` | Battery | read the identification, operating state, state of charge, health and energy, usable capacity, DC power, current, voltage and energy, load cycle count, battery type, nominal capacity and charge/discharge power, maximum cycles per day and internal temperature |

Inverter use case for the monitoring appliance, e.g. a CEM, which reads data of PV, battery and hybrid inverters:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Monitoring of Inverter (MOI) | `usecases/ma/moi` | Inverter | read identification, grid code, operating and detailed states, apparent and reactive power, AC yields incl. history, power factor, nominal and battery power limits, internal temperature |

`features/client` adds the `StateInformation` client feature and measurement series requests used by this use case.

Energy management use cases for the CEM:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Incentive Table based Power Consumption Management (ITPCM) | `usecases/cem/itpcm` | Energy Consumer (heat pump) | read the negotiation options, write the committed and preliminary incentive tables when requested or writeable, read the committed and preliminary power plans |

Grid use cases for the CEM, which receives limits from the grid operator:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Power Envelope (POEN) | `usecases/cem/poen` | Transmission Broker | receive and validate consumption, production and fallback limit curves, provide the curve constraints and the default fallback curves |

`features/server` adds the `TimeSeries` server feature used by this use case.

Grid use cases for the CEM, which receives tariffs from the energy service provider and the grid operator:

| Use case | Package | Remote actor | Functionality |
|---|---|---|---|
| Time of Use Tariff (TOUT) | `usecases/cem/tout` | Energy Broker, Transmission Broker | receive and validate incentive tables with the price of energy and the transmission fee for consumption and production, request a tariff update |

`features/server` adds the `IncentiveTable` server feature used by this use case.

## Introduction

This library provides a foundation for implementing [EEBUS](https://eebus.org) use cases in [go](https://golang.org). It uses the SHIP implementation [ship-go](https://github.com/evcc-io/ship-go) and the SPINE implementation [spine-go](https://github.com/evcc-io/spine-go).

Basic understanding of the EEBUS concepts SHIP and SPINE to use this library is required. Please check the corresponding specifications on the [EEBUS downloads website](https://www.eebus.org/media-downloads/).

The supported functionality contains:

- Support for SHIP 1.0.1 via [ship-go](https://github.com/evcc-io/ship-go)
- Support for SPINE 1.3.0 via [spine-go](https://github.com/evcc-io/spine-go)
- Certificate handling
- mDNS Support, incl. avahi support
- Connection (websocket) handling, including reconnection and double connections
- Support for handling pairing of devices

## Packages

- `api`: global API interface definitions and eebus service configuration
- `features/client`: provides feature helpers with the local SPINE feature having the client role and the remote SPINE feature being the server for easy access to commonly used functions
- `features/server`: provides feature helpers with the local SPINE feature having the server role for easy access to commonly used functions
- `service`: central package which provides access to SHIP and SPINE. Use this to create the EEBUS service, its configuration and connect to remote EEBUS services
- `usecases`: containing actor and use case based implementations with use case scenario based APIs and events

## Examples

The examples folder contains a few demo applications using this stack. These do **not** provide complete implementations of any use case, but are intended as usage guidelines for the eebus-go stack in general and to have a quick demo.

Therefore, please do not expect any of these examples to provide any meaningful functionality on their own, but instead view them as rough guidelines on the functionality you could implement using the eebus-go stack.

### Controlbox

This includes example code for sending an LPC limit 5 seconds after connecting to a compatible device that can receive LPC limits.

#### First Run

```sh
go run examples/controlbox/main.go -port 4713
```

`4713` is the example server port that this process should listen on

The certificate and key and the local SKI will be generated and printed. You should then save the certificate and the key to a file.

#### General Usage

```sh
Usage: go run examples/controlbox/main.go -port <serverport> [-certpath <certfile>] [-keypath <keyfile>] [-remoteski <remoteski>] [-target <pairing target>] [-target <pairing target>...]
```

- `remoteski` is the SKI of the remote device or service you want to connect to
- `certfile` is a local file containing the generated certificate in the first usage run
- `keyfile` is a local file containing the generated key in the first usage run
- `pairing target` can be a SHIP QR Code or in this format: `SKI=...,Fingerprint=...,ShipID=...,Secret=hex`

### HEMS

This includes example code for accepting LPC and LPP limits from a control box, receiving and printing data to the console from battery (VABD) and pv inverters (VAPD) and grid connection point data (MGCP).

#### First Run

```sh
go run examples/hems/main.go -port 4714
```

`4714` is the example server port that this process should listen on

The certificate and key and the local SKI will be generated and printed. You should then save the certificate and the key to a file.

#### General Usage

```sh
Usage: go run examples/hems/main.go -port <serverport> [-certpath <certfile>] [-keypath <keyfile>] [-remoteski <remoteski>] [-secret <secret>]
```

- `remoteski` is the SKI of the remote device or service you want to connect to
- `certfile` is a local file containing the generated certificate in the first usage run
- `keyfile` is a local file containing the generated key in the first usage run
- `secret` is a hexadecimal secret key as specified by SHIP Pairing Service Specificiation

### EVSE

This includes example code for accepting LPC from a control box.

#### First Run

```sh
go run examples/hems/main.go -port 4715
```

`4715` is the example server port that this process should listen on

The certificate and key and the local SKI will be generated and printed. You should then save the certificate and the key to a file.

#### General Usage

```sh
Usage: go run examples/evse/main.go -port <serverport> [-certpath <certfile>] [-keypath <keyfile>] [-remoteski <remoteski>] [-secret <secret>]
```

- `remoteski` is the SKI of the remote device or service you want to connect to
- `certfile` is a local file containing the generated certificate in the first usage run
- `keyfile` is a local file containing the generated key in the first usage run
- `secret` is a hexadecimal secret key as specified by SHIP Pairing Service Specificiation

### Explanation

The remoteski is from the eebus service to connect to.
If no certfile or keyfile are provided, they are generated and printed in the console so they can be saved in a file and later used again. The local SKI is also printed.

## SHIP implementation notes

- Double connection handling is not implemented according to SHIP 12.2.2. Instead the connection initiated by the higher SKI will be kept. Much simpler and always works
- PIN Verification is _NOT_ supported other than SHIP 13.4.4.3.5.1 _"none"_ PIN state is supported!
- Access Methods SHIP 13.4.6 only supports the most basic scenario and only works after PIN verification state is completed.
- Supported registration mechanisms (SHIP 5):
  - auto accept (without any interaction mechanism!)
  - user verification

This approach has been tested with:

- Elli Charger Connect
- Porsche Mobile Charger Connect
- SMA Home Energy Manager 2.0

## Interfaces

### Verbose logging

Use `SetLogger` on `Service` to set the logger which needs to conform to the `logging.Logging` interface of [ship-go](https://github.com/evcc-io/ship-go).

Example:

```go
configuration = service.NewConfiguration(...)
h.myService = service.NewEEBUSService(configuration, h)
h.myService.SetLogging(h)
```
