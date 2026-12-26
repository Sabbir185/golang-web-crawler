export function withProtocol(address: string): string {
  const trimmed = address.trim();
  return /^[a-z][a-z\d+.-]*:/i.test(trimmed) ? trimmed : `https://${trimmed}`;
}

export function hostOf(address: string): string {
  try {
    return new URL(address).hostname.replace(/^www\./, "");
  } catch {
    return address;
  }
}

export function pathOf(address: string): string {
  try {
    const { pathname, search } = new URL(address);
    return pathname === "/" ? "" : decodeURI(pathname + search);
  } catch {
    return "";
  }
}
