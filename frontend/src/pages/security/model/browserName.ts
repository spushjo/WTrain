// The first match wins: most browsers also name Chrome or Safari, and an iPhone also names Mac OS X.
const browsers: Array<[RegExp, string]> = [
  [/\bEdg(A|iOS)?\//, "Edge"],
  [/\bOP[RT]\//, "Opera"],
  [/\bYaBrowser\//, "Yandex Browser"],
  [/\bSamsungBrowser\//, "Samsung Internet"],
  [/\b(Firefox|FxiOS)\//, "Firefox"],
  [/\b(Chrome|HeadlessChrome|CriOS)\//, "Chrome"],
  [/\bVersion\/.*\bSafari\//, "Safari"],
];
const systems: Array<[RegExp, string]> = [
  [/\biPhone\b/, "iPhone"],
  [/\biPad\b/, "iPad"],
  [/\bAndroid\b/, "Android"],
  [/\bWindows\b/, "Windows"],
  [/\bCrOS\b/, "ChromeOS"],
  [/\bMac OS X\b/, "macOS"],
  [/\bLinux\b/, "Linux"],
];

// What a user agent says in short, or null when it is no client this knows. Without a browser it is
// an app on iOS, such as WTrain opened from the home screen.
export function clientOf(
  userAgent: string,
): { browser: string | null; system: string } | null {
  const find = (names: Array<[RegExp, string]>) =>
    names.find(([pattern]) => pattern.test(userAgent))?.[1];
  const browser = find(browsers);
  const system = find(systems);
  if (!system) return null;
  if (browser) return { browser, system };
  return /\bAppleWebKit\/.*\bMobile\//.test(userAgent)
    ? { browser: null, system }
    : null;
}
