// SPDX-FileCopyrightText: 2020-2026 Honey Badger Universe LLC
// SPDX-License-Identifier: GPL-3.0-or-later

export interface UserExternalAuthUnlinkRequest {
    readonly externalAuthType: string;
    readonly password: string;
}

export interface UserExternalAuthInfoResponse {
    readonly externalAuthCategory: string;
    readonly externalAuthType: string;
    readonly linked: boolean;
    readonly externalUsername?: string;
    readonly createdAt?: number;
}
