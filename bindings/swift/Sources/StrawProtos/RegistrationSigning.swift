import CryptoKit
import Foundation

/// Canonical Ed25519 registration signing for the Straw worker protocol.
public enum StrawRegistrationSigning {
    private static let domain = Data("straw.v1.register\n".utf8)

    /// Returns the canonical bytes covered by a registration signature.
    public static func payload(for request: Straw_V1_RegisterRequest) -> Data {
        var result = domain
        result.append(contentsOf: request.workerID.utf8)
        result.append(0x0A)
        result.append(contentsOf: request.credentialID.utf8)
        result.append(0x0A)
        result.append(contentsOf: request.executorType.utf8)
        result.append(0x0A)
        result.append(contentsOf: "\(request.protocolMajor).\(request.protocolMinor)".utf8)
        result.append(0x0A)
        result.append(contentsOf: "\(request.nonce.count):".utf8)
        result.append(request.nonce)
        result.append(0x0A)
        result.append(contentsOf: "\(request.issuedAtUnixMs)".utf8)

        let profiles = bytewiseUniqueProfiles(request.supportedFingerprintProfiles)
        if request.protocolMinor >= 1, !profiles.isEmpty {
            result.append(0x0A)
            result.append(contentsOf: "\(profiles.count)".utf8)
            for profile in profiles {
                result.append(0x0A)
                result.append(contentsOf: "\(profile.utf8.count):".utf8)
                result.append(contentsOf: profile.utf8)
            }
        }

        return result
    }

    private static func bytewiseUniqueProfiles(_ profiles: [String]) -> [String] {
        let sorted = profiles.sorted {
            $0.utf8.lexicographicallyPrecedes($1.utf8)
        }
        var result: [String] = []
        var previous: Data?
        for profile in sorted {
            let bytes = Data(profile.utf8)
            if bytes != previous {
                result.append(profile)
                previous = bytes
            }
        }
        return result
    }

    /// Signs a registration request with a 32-byte Ed25519 private-key seed.
    public static func sign(
        _ request: Straw_V1_RegisterRequest,
        privateKeySeed: Data
    ) throws -> Data {
        let key = try Curve25519.Signing.PrivateKey(rawRepresentation: privateKeySeed)
        return try key.signature(for: payload(for: request))
    }

    /// Verifies a registration signature with a 32-byte Ed25519 public key.
    public static func verify(
        _ signature: Data,
        for request: Straw_V1_RegisterRequest,
        publicKey: Data
    ) -> Bool {
        guard let key = try? Curve25519.Signing.PublicKey(rawRepresentation: publicKey) else {
            return false
        }
        return key.isValidSignature(signature, for: payload(for: request))
    }
}
