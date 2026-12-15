export function isPasskeySupported() {
    return typeof window !== 'undefined' && typeof window.PublicKeyCredential !== 'undefined' && !!navigator.credentials;
}

export function base64UrlToUint8Array(base64url) {
    const padded = String(base64url || '')
        .replace(/-/g, '+')
        .replace(/_/g, '/')
        .padEnd(Math.ceil(String(base64url || '').length / 4) * 4, '=');
    const binary = atob(padded);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
        bytes[i] = binary.charCodeAt(i);
    }
    return bytes;
}

export function bufferToBase64Url(buffer) {
    const bytes = buffer instanceof Uint8Array ? buffer : new Uint8Array(buffer);
    let binary = '';
    for (let i = 0; i < bytes.byteLength; i++) {
        binary += String.fromCharCode(bytes[i]);
    }
    return btoa(binary).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

export async function startPasskeyRegistration(optionsPayload) {
    if (!isPasskeySupported()) {
        throw new Error('WEBAUTHN_UNSUPPORTED');
    }
    const pk = { ...(optionsPayload?.publicKey || optionsPayload) };
    pk.challenge = base64UrlToUint8Array(pk.challenge);
    pk.user = {
        ...pk.user,
        id: base64UrlToUint8Array(pk.user.id)
    };
    if (Array.isArray(pk.excludeCredentials)) {
        pk.excludeCredentials = pk.excludeCredentials.map(item => ({
            ...item,
            id: base64UrlToUint8Array(item.id)
        }));
    }

    const credential = await navigator.credentials.create({ publicKey: pk });
    if (!credential) {
        throw new Error('WEBAUTHN_CANCELLED');
    }

    const transports = typeof credential.response.getTransports === 'function'
        ? credential.response.getTransports()
        : undefined;

    return {
        id: credential.id,
        rawId: bufferToBase64Url(credential.rawId),
        type: credential.type,
        authenticatorAttachment: credential.authenticatorAttachment || undefined,
        clientExtensionResults: credential.getClientExtensionResults ? credential.getClientExtensionResults() : {},
        response: {
            attestationObject: bufferToBase64Url(credential.response.attestationObject),
            clientDataJSON: bufferToBase64Url(credential.response.clientDataJSON),
            transports
        }
    };
}

export async function startPasskeyAuthentication(optionsPayload) {
    if (!isPasskeySupported()) {
        throw new Error('WEBAUTHN_UNSUPPORTED');
    }
    const pk = { ...(optionsPayload?.publicKey || optionsPayload) };
    pk.challenge = base64UrlToUint8Array(pk.challenge);
    if (Array.isArray(pk.allowCredentials)) {
        pk.allowCredentials = pk.allowCredentials.map(item => ({
            ...item,
            id: base64UrlToUint8Array(item.id)
        }));
    }

    const assertion = await navigator.credentials.get({ publicKey: pk });
    if (!assertion) {
        throw new Error('WEBAUTHN_CANCELLED');
    }

    return {
        id: assertion.id,
        rawId: bufferToBase64Url(assertion.rawId),
        type: assertion.type,
        authenticatorAttachment: assertion.authenticatorAttachment || undefined,
        clientExtensionResults: assertion.getClientExtensionResults ? assertion.getClientExtensionResults() : {},
        response: {
            authenticatorData: bufferToBase64Url(assertion.response.authenticatorData),
            clientDataJSON: bufferToBase64Url(assertion.response.clientDataJSON),
            signature: bufferToBase64Url(assertion.response.signature),
            userHandle: assertion.response.userHandle ? bufferToBase64Url(assertion.response.userHandle) : undefined
        }
    };
}
