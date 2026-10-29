import CryptoKit
import Foundation
import StrawProtos

/// Resolves signed HTTP object references with scope, expiry, size, and SHA-256 checks.
public final class EgressHTTPBodyReferenceResolver: EgressBodyReferenceResolver,
    @unchecked Sendable
{
    private let session: URLSession

    public init(session: URLSession = .shared) {
        self.session = session
    }

    public func resolve(
        _ reference: Straw_V1_BodyRefFrame,
        deploymentID: String,
        requestID: String
    ) async throws -> Data {
        guard case .s3(let object)? = reference.ref else {
            throw failure("unsupported_body_ref")
        }
        let prefix = "deployment/\(deploymentID)/request/\(requestID)/request/"
        guard object.objectKey.hasPrefix(prefix) else {
            throw failure("body_ref_scope_mismatch")
        }
        guard
            object.expiresUnixMs <= 0
                || object.expiresUnixMs > Int64(Date().timeIntervalSince1970 * 1_000)
        else {
            throw failure("body_ref_expired")
        }
        guard let url = URL(string: object.signedURL), !object.signedURL.isEmpty else {
            throw failure("body_ref_url_invalid")
        }

        guard reference.expectedSizeBytes <= UInt64(Int.max) else {
            throw failure("body_ref_too_large")
        }
        do {
            let expectedSize = Int(reference.expectedSizeBytes)
            let (bytes, response) = try await session.bytes(from: url)
            guard let response = response as? HTTPURLResponse,
                (200..<300).contains(response.statusCode)
            else {
                throw failure("body_ref_download_failed")
            }
            var data = Data()
            for try await byte in bytes {
                guard data.count < expectedSize else {
                    throw failure("body_ref_size_mismatch")
                }
                data.append(byte)
            }
            guard data.count == expectedSize else {
                throw failure("body_ref_size_mismatch")
            }
            let digest = SHA256.hash(data: data).map { String(format: "%02x", $0) }.joined()
            guard digest.caseInsensitiveCompare(reference.sha256Hex) == .orderedSame else {
                throw failure("body_ref_checksum_mismatch")
            }
            return data
        } catch is CancellationError {
            throw CancellationError()
        } catch let failure as EgressExecutionError {
            throw failure
        } catch {
            throw failure("body_ref_download_failed")
        }
    }

    private func failure(_ fact: String) -> EgressExecutionError {
        EgressExecutionError(
            code: .bodyRefUnavailable,
            category: .streaming,
            details: ["fact": fact]
        )
    }
}
