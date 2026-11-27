// Returns the longest configured zone (suffix) matching a full domain name.
export const findZoneForDomain = (domainName, zones) => {
    const name = (domainName || '').toLowerCase();
    let best = null;
    for (const zone of zones || []) {
        const suffix = (zone.zone || '').toLowerCase();
        if (!suffix) continue;
        if (name === suffix || name.endsWith(`.${suffix}`)) {
            if (!best || suffix.length > best.zone.length) {
                best = zone;
            }
        }
    }
    return best;
};
