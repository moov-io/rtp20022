[![Moov Banner Logo](https://user-images.githubusercontent.com/20115216/104214617-885b3c80-53ec-11eb-8ce0-9fc745fb5bfc.png)](https://github.com/moov-io)

<p align="center">
  <a href="https://slack.moov.io/">Community</a>
  ·
  <a href="https://moov.io/blog/">Blog</a>
  <br>
  <br>
</p>

[![GoDoc](https://godoc.org/github.com/moov-io/rtp20022?status.svg)](https://godoc.org/github.com/moov-io/rtp20022)
[![Build Status](https://github.com/moov-io/rtp20022/workflows/Go/badge.svg)](https://github.com/moov-io/rtp20022/actions)
[![Coverage Status](https://codecov.io/gh/moov-io/rtp20022/branch/master/graph/badge.svg)](https://codecov.io/gh/moov-io/rtp20022)
[![Go Report Card](https://goreportcard.com/badge/github.com/moov-io/rtp20022)](https://goreportcard.com/report/github.com/moov-io/rtp20022)
[![Repo Size](https://img.shields.io/github/languages/code-size/moov-io/rtp20022?label=project%20size)](https://github.com/moov-io/rtp20022)
[![Apache 2 License](https://img.shields.io/badge/license-Apache2-blue.svg)](https://raw.githubusercontent.com/moov-io/rtp20022/master/LICENSE)
[![Slack Channel](https://img.shields.io/badge/Slack-Moov-e01563)](https://slack.moov.io/)
[![GitHub Stars](https://img.shields.io/github/stars/moov-io/rtp20022)](https://github.com/moov-io/rtp20022)
[![Twitter](https://img.shields.io/twitter/follow/moov?style=social)](https://twitter.com/moov?lang=en)

## moov-io/rtp20022

Moov's mission is to give developers an easy way to create and integrate bank processing into their own software products. Our open source projects are each focused on solving a single responsibility in financial services and designed around performance, scalability, and ease of use.

This repository contains a subset of ISO 20022 messages for RTP payments. ISO 20022 is a standard for electronic data interchange between financial institutions. It describes a metadata repository containing descriptions of messages and business processes, and a maintenance process for the repository content. The standard covers financial information transferred between financial institutions that includes payment transactions, securities trading and settlement information, credit and debit card transactions, and other financial information.

## Project Status

The Go types in `gen/` are generated from the TCH XSDs with [moov-io/xsd2go](https://github.com/moov-io/xsd2go). This project is used to generate messages and pass certification of 2.9 and 3.0 RTP/TCH releases. Please star the project if you are interested in its progress, and open an issue if you encounter bugs, unclear documentation, or have feature suggestions. Thanks!

This repository is a Go library. It does not ship a CLI or HTTP server.

## Usage

### Go Library

Start a new module, then write your code (for example `main.go` with the sample below) so that the module imports this library. Then add the library and run `go mod tidy`:

```
go mod init example
# write main.go, which imports github.com/moov-io/rtp20022 packages
go get github.com/moov-io/rtp20022@latest
go mod tidy
```

`go mod tidy` makes sure that `go.sum` includes the library's dependencies (including `github.com/moov-io/base`). If you run `go get` and `go mod tidy` before any file imports the library, `go mod tidy` removes the library again. A later build then fails with `no required module provides package github.com/moov-io/rtp20022/...`.

This project requires **Go 1.26 or higher**.

The `messages.Message` type can read and write XML-encoded TCH RTP messages. Use the `NewXxxMessage()` constructors when writing so the document is created with the required `xmlns` prefixes. Reading TCH messages that already use prefixes (for example `head:` and `ct:`) works with `encoding/xml` and this package's custom unmarshaler. Go still has [general limitations around XML namespace prefixes](https://github.com/golang/go/issues/13400); the constructors exist so you do not have to assemble those prefixes yourself.

Runnable parse and generate examples live in `pkg/rtp/example_test.go`. They use `messages.Message`, `messages.NewPacs008Message()`, `Validate()`, and the ID helpers in `pkg/rtp`.

```go
package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"time"

	"github.com/moov-io/rtp20022/gen/head_001_001_01"
	"github.com/moov-io/rtp20022/gen/messages"
	"github.com/moov-io/rtp20022/gen/pacs_008_001_08"
	"github.com/moov-io/rtp20022/pkg/rtp"
)

func party(memberID string) head_001_001_01.Party9ChoiceBAHTCH {
	return head_001_001_01.Party9ChoiceBAHTCH{
		FIId: &head_001_001_01.BranchAndFinancialInstitutionIdentification5BAHTCH{
			FinInstnId: head_001_001_01.FinancialInstitutionIdentification8BAH{
				ClrSysMmbId: head_001_001_01.ClearingSystemMemberIdentification2ADMN{
					MmbId: head_001_001_01.Min11Max11Text(memberID),
				},
			},
		},
	}
}

func agent(memberID string) pacs_008_001_08.BranchAndFinancialInstitutionIdentification6TCH {
	return pacs_008_001_08.BranchAndFinancialInstitutionIdentification6TCH{
		FinInstnId: pacs_008_001_08.FinancialInstitutionIdentification18TCH{
			ClrSysMmbId: pacs_008_001_08.ClearingSystemMemberIdentification2TCH{
				MmbId: pacs_008_001_08.Max35TextTCH3(memberID),
			},
		},
	}
}

func main() {
	// Parse a prefixed TCH sample from a clone of this repository
	input, err := os.ReadFile("pkg/rtp/test/testdata/pacs008.xml")
	if err != nil {
		panic(err)
	}
	var parsed messages.Message
	if err := xml.Unmarshal(input, &parsed); err != nil {
		panic(err)
	}
	fmt.Println(parsed.CreditTransfer.FIToFICstmrCdtTrf.GrpHdr.MsgId)

	// Document-level Validate() checks only the pacs.008 document.
	fmt.Println(parsed.CreditTransfer.Validate() == nil)
	// Whole-message Validate() also checks the AppHdr, which is blank in this sample.
	fmt.Println(parsed.Validate() == nil)

	// Generate a pacs.008 message with the required namespace prefixes.
	// Use a fixed time and serial number so the output is the same on each run.
	now := time.Date(2023, 7, 13, 15, 29, 36, 0, rtp.Eastern())
	serial := rtp.PaddedSerial("1")
	participantID := "234567891T1"
	amount := pacs_008_001_08.ActiveCurrencyAndAmount{
		Value: 46154.49,
		Ccy:   pacs_008_001_08.ActiveCurrencyCodeUsd,
	}

	msg := messages.NewPacs008Message()
	msg.AppHdr.Fr = party(participantID)
	msg.AppHdr.To = party("000000010B1")
	msg.AppHdr.BizMsgIdr = head_001_001_01.Max35TextTCH(rtp.BusinessID(now, participantID, "OTS", serial))
	msg.AppHdr.MsgDefIdr = "pacs.008.001.08"
	msg.AppHdr.CreDt = rtp.ISODateTime(now)
	msg.CreditTransfer = &pacs_008_001_08.DocumentTCH{
		FIToFICstmrCdtTrf: pacs_008_001_08.FIToFICustomerCreditTransferV08TCH{
			GrpHdr: pacs_008_001_08.GroupHeader93TCH{
				MsgId:             pacs_008_001_08.Max35TextTCH(rtp.MessageID(now, participantID, "OTS", serial)),
				CreDtTm:           rtp.ISODateTime(now),
				NbOfTxs:           "1",
				TtlIntrBkSttlmAmt: amount,
				IntrBkSttlmDt:     rtp.UnmarshalISODate("2023-07-13"),
				SttlmInf: pacs_008_001_08.SettlementInstruction7TCH{
					SttlmMtd: pacs_008_001_08.SettlementMethod1CodeClrg,
					ClrSys: pacs_008_001_08.ClearingSystemIdentification3Choice{
						Cd: rtp.Ptr(pacs_008_001_08.ExternalCashClearingSystem1CodeTch),
					},
				},
			},
			CdtTrfTxInf: pacs_008_001_08.CreditTransferTransaction39TCH{
				PmtId: pacs_008_001_08.PaymentIdentification7TCH{
					InstrId:    pacs_008_001_08.Max35TextTCH2(rtp.InstructionID(now, participantID, "CXIA", serial)),
					EndToEndId: "EOTS",
					TxId:       pacs_008_001_08.Max35Text(rtp.TransactionID(now, participantID, "CXIA", serial)),
				},
				PmtTpInf: pacs_008_001_08.PaymentTypeInformation28TCH{
					SvcLvl: pacs_008_001_08.ServiceLevel8Choice{
						Cd: rtp.Ptr(pacs_008_001_08.ExternalServiceLevel1CodeSdva),
					},
					LclInstrm: pacs_008_001_08.LocalInstrument2Choice{
						Prtry: rtp.Ptr(pacs_008_001_08.LocalPropStandard),
					},
					CtgyPurp: pacs_008_001_08.CategoryPurpose1Choice{
						Prtry: rtp.Ptr(pacs_008_001_08.CatePurpPropBusiness),
					},
				},
				IntrBkSttlmAmt: amount,
				ChrgBr:         pacs_008_001_08.ChargeBearerType1CodeSlev,
				InstgAgt:       agent("234567891"),
				InstdAgt:       agent("000000010"),
				Dbtr:           pacs_008_001_08.PartyIdentification135TCH3{Nm: "MRS. GREEN"},
				DbtrAcct: pacs_008_001_08.CashAccount38TCH{
					Id: pacs_008_001_08.AccountIdentification4Choice{
						Othr: &pacs_008_001_08.GenericAccountIdentification1{Id: "US88664715164441"},
					},
				},
				DbtrAgt: agent("234567891"),
				CdtrAgt: agent("000000010"),
				Cdtr:    pacs_008_001_08.PartyIdentification135TCH3{Nm: "Participant Valid model"},
				CdtrAcct: pacs_008_001_08.CashAccount38TCH2{
					Id: pacs_008_001_08.AccountIdentification4Choice{
						Othr: &pacs_008_001_08.GenericAccountIdentification1{Id: "42341169728762787"},
					},
				},
			},
		},
	}

	if err := msg.Validate(); err != nil {
		panic(err)
	}
	out, err := xml.MarshalIndent(msg, "", "    ")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
}
```

The parse step reads `pkg/rtp/test/testdata/pacs008.xml`. This file is only in a clone of this repository, so run the sample from the root of the clone, or copy the file to the same path.

The sample prints this output:

```
M20230713234567891T1BOTS02083825666
true
false
<Message xmlns="urn:tch" xmlns:head="urn:iso:std:iso:20022:tech:xsd:head.001.001.01" xmlns:ct="urn:iso:std:iso:20022:tech:xsd:pacs.008.001.08">
    <AppHdr>
        <head:Fr>
            <head:FIId>
                <head:FinInstnId>
                    <head:ClrSysMmbId>
                        <head:MmbId>234567891T1</head:MmbId>
                    </head:ClrSysMmbId>
                </head:FinInstnId>
            </head:FIId>
        </head:Fr>
        <head:To>
            <head:FIId>
                <head:FinInstnId>
                    <head:ClrSysMmbId>
                        <head:MmbId>000000010B1</head:MmbId>
                    </head:ClrSysMmbId>
                </head:FinInstnId>
            </head:FIId>
        </head:To>
        <head:BizMsgIdr>B20230713234567891T1BOTS00000000001</head:BizMsgIdr>
        <head:MsgDefIdr>pacs.008.001.08</head:MsgDefIdr>
        <head:CreDt>2023-07-13T15:29:36</head:CreDt>
    </AppHdr>
    <CreditTransfer>
        <ct:FIToFICstmrCdtTrf>
            <ct:GrpHdr>
                <ct:MsgId>M20230713234567891T1BOTS00000000001</ct:MsgId>
                <ct:CreDtTm>2023-07-13T15:29:36</ct:CreDtTm>
                <ct:NbOfTxs>1</ct:NbOfTxs>
                <ct:TtlIntrBkSttlmAmt Ccy="USD">46154.49</ct:TtlIntrBkSttlmAmt>
                <ct:IntrBkSttlmDt>2023-07-13</ct:IntrBkSttlmDt>
                <ct:SttlmInf>
                    <ct:SttlmMtd>CLRG</ct:SttlmMtd>
                    <ct:ClrSys>
                        <ct:Cd>TCH</ct:Cd>
                    </ct:ClrSys>
                </ct:SttlmInf>
            </ct:GrpHdr>
            <ct:CdtTrfTxInf>
                <ct:PmtId>
                    <ct:InstrId>20230713234567891T1BCXIA00000000001</ct:InstrId>
                    <ct:EndToEndId>EOTS</ct:EndToEndId>
                    <ct:TxId>20230713234567891T1BCXIA00000000001</ct:TxId>
                </ct:PmtId>
                <ct:PmtTpInf>
                    <ct:SvcLvl>
                        <ct:Cd>SDVA</ct:Cd>
                    </ct:SvcLvl>
                    <ct:LclInstrm>
                        <ct:Prtry>STANDARD</ct:Prtry>
                    </ct:LclInstrm>
                    <ct:CtgyPurp>
                        <ct:Prtry>BUSINESS</ct:Prtry>
                    </ct:CtgyPurp>
                </ct:PmtTpInf>
                <ct:IntrBkSttlmAmt Ccy="USD">46154.49</ct:IntrBkSttlmAmt>
                <ct:ChrgBr>SLEV</ct:ChrgBr>
                <ct:InstgAgt>
                    <ct:FinInstnId>
                        <ct:ClrSysMmbId>
                            <ct:MmbId>234567891</ct:MmbId>
                        </ct:ClrSysMmbId>
                    </ct:FinInstnId>
                </ct:InstgAgt>
                <ct:InstdAgt>
                    <ct:FinInstnId>
                        <ct:ClrSysMmbId>
                            <ct:MmbId>000000010</ct:MmbId>
                        </ct:ClrSysMmbId>
                    </ct:FinInstnId>
                </ct:InstdAgt>
                <ct:Dbtr>
                    <ct:Nm>MRS. GREEN</ct:Nm>
                </ct:Dbtr>
                <ct:DbtrAcct>
                    <ct:Id>
                        <ct:Othr>
                            <ct:Id>US88664715164441</ct:Id>
                        </ct:Othr>
                    </ct:Id>
                </ct:DbtrAcct>
                <ct:DbtrAgt>
                    <ct:FinInstnId>
                        <ct:ClrSysMmbId>
                            <ct:MmbId>234567891</ct:MmbId>
                        </ct:ClrSysMmbId>
                    </ct:FinInstnId>
                </ct:DbtrAgt>
                <ct:CdtrAgt>
                    <ct:FinInstnId>
                        <ct:ClrSysMmbId>
                            <ct:MmbId>000000010</ct:MmbId>
                        </ct:ClrSysMmbId>
                    </ct:FinInstnId>
                </ct:CdtrAgt>
                <ct:Cdtr>
                    <ct:Nm>Participant Valid model</ct:Nm>
                </ct:Cdtr>
                <ct:CdtrAcct>
                    <ct:Id>
                        <ct:Othr>
                            <ct:Id>42341169728762787</ct:Id>
                        </ct:Othr>
                    </ct:Id>
                </ct:CdtrAcct>
            </ct:CdtTrfTxInf>
        </ct:FIToFICstmrCdtTrf>
    </CreditTransfer>
</Message>
```

### Validation

Each message type has a `Validate()` method. `messages.Message` also has a `Validate()` method:

- Document-level `Validate()`, for example `msg.CreditTransfer.Validate()`, checks only that document.
- Whole-message `Validate()`, `msg.Validate()`, checks the `AppHdr` and each document in the message.

Most files in `pkg/rtp/test/testdata` have a blank `AppHdr`. For these files, document-level `Validate()` passes, but whole-message `Validate()` fails.

`Validate()` checks only rules from the TCH XSDs. It does not check all of them. It does not check these conditions:

- A required date or time that is not set. A zero `ISODate` is written as `0000-00-00`, and a zero `ISODateTime` is written as `0001-01-01T00:00:00`. `Validate()` accepts both values. The XSD rejects `0000-00-00`. The XSD accepts `0001-01-01T00:00:00`, but this value is not a real timestamp.
- Empty `AppHdr` parties (`Fr` and `To`). The XSD requires a party (`FIId`) in each of them, but `Validate()` accepts empty parties.
- TCH business rules, for example a reject reason on a rejected message.

Validate the XML against the XSDs in `xsd/` and check the TCH business rules in your application before you send a message.

### Dates, times, and IDs

RTP uses US Eastern time. `rtp.ISODateTime` writes each timestamp in US Eastern time, with no UTC offset. For example, `2023-07-13T15:29:36` is 15:29:36 Eastern time. A timestamp in a different location is converted to US Eastern time first. The ID helpers `MessageID`, `InstructionID`, `TransactionID`, `BusinessID`, and `CaseAssignmentID` use the US Eastern date of the given time. `AdmnMessageID` uses the US Eastern date and time.

### Supported messages

The library covers the following TCH message types. Each constructor returns a `*messages.Message` with the correct XML namespaces for writing.

| Message | Constructor |
| --- | --- |
| acmt.022.001.02 (`TokenIdentification`) | `NewAcmt022Message()` |
| admi.002.001.01 (`MessageReject`) | `NewAdmi002Message()` |
| admi.004.001.02 (`SystemNotificationEvent`) | `NewAdmi004Message()` |
| admn.001.001.01 (`SignOnRequest`) | `NewAdmn001Message()` |
| admn.002.001.01 (`SignOnResponse`) | `NewAdmn002Message()` |
| admn.003.001.01 (`SignOffRequest`) | `NewAdmn003Message()` |
| admn.004.001.01 (`SignOffResponse`) | `NewAdmn004Message()` |
| admn.005.001.01 (`EchoRequest`) | `NewAdmn005Message()` |
| admn.006.001.01 (`EchoResponse`) | `NewAdmn006Message()` |
| admn.007.001.01 (`ParticipantReport`) | `NewAdmn007Message()` |
| admn.008.001.01 (`ParticipantReportResponse`) | `NewAdmn008Message()` |
| camt.026.001.07 (`RequestForInformation`) | `NewCamt026Message()` |
| camt.028.001.09 (`ResponseRequestForInformation`) | `NewCamt028Message()` |
| camt.029.001.09 (`ResponseReturnOfFunds`) | `NewCamt029Message()` |
| camt.035.001.05 (`Acknowledgement`) | `NewCamt035Message()` |
| camt.056.001.08 (`ReturnOfFunds`) | `NewCamt056Message()` |
| pacs.002.001.10 (`MessageStatusReport`) | `NewPacs002Message()` |
| pacs.008.001.08 (`CreditTransfer`) | `NewPacs008Message()` |
| pacs.009.001.08 (`FICreditTransfer`) | `NewPacs009Message()` |
| pacs.028.001.03 (`PaymentStatusRequest`) | `NewPacs028Message()` |
| pain.013.001.07 (`PaymentRequest`) | `NewPain013Message()` |
| pain.014.001.07 (`ResponsePaymentRequest`) | `NewPain014Message()` |
| remt.001.001.04 (`StandaloneRemittance`) | `NewRemt001Message()` |

ID helpers for writing messages are in `pkg/rtp`, including `MessageID`, `InstructionID`, `TransactionID`, and `AdmnMessageID`.

### Regenerating code

The types in `gen/` are produced by [moov-io/xsd2go](https://github.com/moov-io/xsd2go) from the XSDs in `xsd/`, not by `aqwari.net/xml/cmd/xsdgen`. To regenerate:

```
make generate
```

`make generate` runs `scripts/generate.sh`, which runs pinned versions of `moovio_xsd2go` and `goimports` with `go run` and then formats the generated files. `make check-generate` fails if regenerating changes the committed `gen/` code; CI runs it on every pull request. To update the generator, change the versions in both the `makefile` and `scripts/generate.sh` and commit the regenerated code with them. `make install-generator` still installs the same pinned versions if you want the binaries on your `PATH`.

## Getting Help

 channel | info
 ------- | -------
Twitter [@moov](https://twitter.com/moov) | You can follow Moov.io's Twitter feed to get updates on our project(s). You can also tweet us questions or just share blogs or stories.
[GitHub Issue](https://github.com/moov-io/rtp20022/issues/new) | If you are able to reproduce a problem please open a GitHub Issue under the specific project that caused the error.
[moov-io slack](https://slack.moov.io/) | Join our slack channel (`#rtp20022`) to have an interactive discussion about the development of the project.

## Supported and Tested Platforms

- 64-bit Linux (Ubuntu, Debian), macOS, and Windows

## License

Apache License 2.0 - See [LICENSE](LICENSE) for details.
