import Foundation
import StrawProtos
import SwiftProtobuf
import XCTest

final class StrawProtosTests: XCTestCase {
    func testDeterministicEnvelopeFixture() throws {
        var ack = Straw_V1_AssignAck()
        ack.code = .assignAckAccepted

        var envelope = Straw_V1_Envelope()
        envelope.requestID = "req-fixture"
        envelope.deploymentID = "deployment-fixture"
        envelope.protocolMajor = 1
        envelope.protocolMinor = 2
        envelope.attempt = 1
        envelope.assignAck = ack

        var options = BinaryEncodingOptions()
        options.useDeterministicOrdering = true
        XCTAssertEqual(
            try envelope.serializedData(options: options).hex,
            "0a0b7265712d6669787475726512126465706c6f796d656e742d66697874757265280130023801ca01020801"
        )
    }

    func testUnknownFieldSurvivesRoundTrip() throws {
        let wireHex =
            "0a0b7265712d6669787475726512126465706c6f796d656e742d66697874757265"
            + "280130023801ca01020801f00b01"
        let wire = try Data(hex: wireHex)
        let decoded = try Straw_V1_Envelope(serializedBytes: wire)
        XCTAssertFalse(decoded.unknownFields.data.isEmpty)

        let roundTrip = try Straw_V1_Envelope(serializedBytes: decoded.serializedData())
        XCTAssertEqual(roundTrip.unknownFields.data, decoded.unknownFields.data)
    }

    func testUnknownEnumNumberIsPreserved() throws {
        let value = Straw_V1_AssignAckCode(rawValue: 99)
        XCTAssertEqual(value, .UNRECOGNIZED(99))
        XCTAssertEqual(value?.rawValue, 99)
    }

    func testOptionalPresenceIsPreserved() {
        var error = Straw_V1_ErrorFrame()
        XCTAssertFalse(error.hasUpstreamStatus)
        error.upstreamStatus = 0
        XCTAssertTrue(error.hasUpstreamStatus)
        error.clearUpstreamStatus()
        XCTAssertFalse(error.hasUpstreamStatus)
    }

    func testRegistrationSigningFixture() throws {
        var request = Straw_V1_RegisterRequest()
        request.workerID = "worker-fixture"
        request.credentialID = "credential-fixture"
        request.executorType = "http"
        request.protocolMajor = 1
        request.protocolMinor = 2
        request.nonce = try Data(hex: "00112233445566778899aabbccddeeff")
        request.issuedAtUnixMs = 1_700_000_000_123
        request.supportedFingerprintProfiles = ["chrome_120"]

        let payload = StrawRegistrationSigning.payload(for: request)
        XCTAssertEqual(
            payload.hex,
            "73747261772e76312e72656769737465720a776f726b65722d666978747572650a63726564656e7469616c2d666978747572650a687474700a312e320a31363a00112233445566778899aabbccddeeff0a313730303030303030303132330a310a31303a6368726f6d655f313230"
        )

        let seed = try Data(hex: "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f")
        let signature = try StrawRegistrationSigning.sign(request, privateKeySeed: seed)
        let fixtureSignatureHex =
            "18b1a9dd56bde914edb38732fb2cfa9e5f5a8168a26224e3060dd70903124ec7"
            + "01ae1eba89596d5cb0616d97c918603a73cceba72335b9d0b9ca83b6af66c10b"
        let fixtureSignature = try Data(hex: fixtureSignatureHex)
        XCTAssertEqual(signature.count, 64)
        let publicKey = try Data(
            hex: "03a107bff3ce10be1d70dd18e74bc09967e4d6309ba50d5f1ddc8664125531b8"
        )
        XCTAssertTrue(
            StrawRegistrationSigning.verify(
                signature,
                for: request,
                publicKey: publicKey
            )
        )
        XCTAssertTrue(
            StrawRegistrationSigning.verify(
                fixtureSignature,
                for: request,
                publicKey: publicKey
            )
        )
    }

    func testRegistrationProfilesUseBytewiseOrderingAndDeduplication() {
        var request = Straw_V1_RegisterRequest()
        request.protocolMinor = 2
        request.supportedFingerprintProfiles = ["é", "e\u{301}", "é"]

        var expected = Data("straw.v1.register\n\n\n\n0.2\n0:\n0\n2\n3:".utf8)
        expected.append(contentsOf: "e\u{301}".utf8)
        expected.append(contentsOf: "\n2:".utf8)
        expected.append(contentsOf: "é".utf8)
        XCTAssertEqual(StrawRegistrationSigning.payload(for: request), expected)
    }
}

extension Data {
    fileprivate init(hex: String) throws {
        guard hex.count.isMultiple(of: 2) else {
            throw HexError.invalid
        }
        var result = Data(capacity: hex.count / 2)
        var index = hex.startIndex
        while index < hex.endIndex {
            let next = hex.index(index, offsetBy: 2)
            guard let byte = UInt8(hex[index..<next], radix: 16) else {
                throw HexError.invalid
            }
            result.append(byte)
            index = next
        }
        self = result
    }

    fileprivate var hex: String {
        map { String(format: "%02x", $0) }.joined()
    }
}

private enum HexError: Error {
    case invalid
}
