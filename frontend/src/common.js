// LOCAL/PROD
// export const API_ADDRESS = "https://test02.cognivea.com/dzi"
// export const API_ADDRESS = "http://localhost:8081"
// export const API_ADDRESS = "https://test02.cognivea.com/dzi1"
//here to map the right api address could be used for the production and local environment
// we could add another parameter to the url to map the right api address for the production and local environment
// the parameter could be fetched from the url and then we could use it to map the right api address for the production and local environment
// so we could use the same code for both production and local environment
// add that paramerter here to fetch the api address from the window.location.href and then we could use it to map the right api address for the production and local environment
export const API_ADDRESS = window.location.href.includes("localhost") ? "http://localhost:8081" : window.location.href.includes("dzi1") ? "https://test02.cognivea.com/dzi1" : "https://test02.cognivea.com/dzi"
export const HOME_ADDRESS = "Home"
export const CAMPAIGN_ADDRESS = "Campaign"
export const ADD_NEW_DZI_ADDRESS = "AddNewDzi"
export const VIEWER_ADDRESS = "Viewer"

export const ANNOTATION_TYPE_TAG = "tagging"
export const ANNOTATION_TYPE_COMMENT = "commenting"

// A -> 0, Z -> 25, AA -> 26, etc.
const LettersToNumber = (str) => {
    if (!str) return NaN;
    const s = String(str).trim().toUpperCase();
    let num = 0;
    for (let i = 0; i < s.length; i++) {
        const c = s.charCodeAt(i);
        if (c < 65 || c > 90) return NaN;
        num = num * 26 + (c - 64);
    }
    return num - 1; // zero-based
};

// 0 -> A, 25 -> Z, 26 -> AA, ...
const NumberToLetters = (num) => {
    let n = Math.floor(Number(num));
    if (isNaN(n) || n < 0) return "";
    let out = "";
    while (n >= 0) {
        out = String.fromCharCode((n % 26) + 65) + out;
        n = Math.floor(n / 26) - 1;
    }
    return out;
};

// Convert "AD.8" or "A" -> numeric (e.g. 29.8 or 0.0)
// Returns NaN for invalid input
export const ColStringToNumber = (s) => {
    if (!s) return NaN;
    const raw = String(s).trim().toUpperCase();
    const m = raw.match(/^([A-Z]{1,2})(?:\.([0-9]))?$/);
    if (!m) return NaN;
    const letters = m[1];
    const digit = m[2] ? Number(m[2]) : 0;
    const base = LettersToNumber(letters);
    if (isNaN(base)) return NaN;
    return base + digit / 10;
};

// Convert numeric (e.g. 29.8 or 0) -> "AD.8" or "A.0"
export const ColNumberToString = (num) => {
    if (num === null || num === undefined || isNaN(num)) return "";
    const base = Math.floor(Number(num));
    const digit = Math.round((Number(num) - base) * 10); // 0..9
    return digit !== 0 ? `${NumberToLetters(base)}.${digit}` : `${NumberToLetters(base)}`;
};

export const normalizeValues = (values = []) => {
  const uniq = Array.from(new Set(values)).sort((a, b) => a - b);
  const mapping = {};
  if (uniq.length === 0) return mapping;

  const key = (v) => String(v);
  let prev = uniq[0];
  // first slot: integer -> floor(prev), fractional -> floor(prev)+1
  let slot = Number.isInteger(prev) ? Math.floor(prev) : Math.floor(prev) + 1;
  mapping[key(prev)] = slot;
  let prevSlot = slot;

  for (let i = 1; i < uniq.length; i++) {
    const curr = uniq[i];
    if (Math.floor(curr) === Math.floor(prev)) {
      // same integer bucket => next consecutive slot
      slot = prevSlot + 1;
    } else {
      // different bucket => advance by ceil(curr - prev)
      slot = prevSlot + Math.ceil(curr - prev);
    }
    mapping[key(curr)] = slot;
    prev = curr;
    prevSlot = slot;
  }

  return mapping; // maps original number (as string) -> normalized integer
};

/**
 * Normalize a tile array's dzi_info.row_val and dzi_info.col_val values.
 * Returns a new array (does not mutate the input).
 */
export const NormalizeTileArray = (tileArray = []) => {
  const rowVals = tileArray.map((t) => t.dzi_info.row_val);
  const colVals = tileArray.map((t) => t.dzi_info.col_val);

  const rowMap = normalizeValues(rowVals);
  const colMap = normalizeValues(colVals);

  return tileArray.map((t) => ({
    ...t,
    dzi_info: {
      ...t.dzi_info,
      row_val: rowMap[String(t.dzi_info.row_val)],
      col_val: colMap[String(t.dzi_info.col_val)],
    },
  }));
};