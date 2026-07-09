export type OffenseKind = 'VIOLATION' | 'CRIME'

export const VIOLATION_TYPES = [
  { value: 'PREKORACENJE_BRZINE', label: 'Prekoračenje brzine' },
  { value: 'VOZNJA_POD_UTICAJEM', label: 'Vožnja pod uticajem alkohola' },
  { value: 'NEPROPISNO_PARKIRANJE', label: 'Nepropisno parkiranje' },
  { value: 'PROLAZAK_KROZ_CRVENO', label: 'Prolazak kroz crveno svetlo' },
  { value: 'NEKORISCENJE_POJASA', label: 'Nekorišćenje pojasa' },
  { value: 'KORISCENJE_TELEFONA', label: 'Korišćenje telefona u vožnji' },
]

export const CRIME_TYPES = [
  { value: 'KRADJA', label: 'Krađa' },
  { value: 'RAZBOJNISTVO', label: 'Razbojništvo' },
  { value: 'PREVARA', label: 'Prevara' },
  { value: 'NASILJE_U_PORODICI', label: 'Nasilje u porodici' },
  { value: 'UTAJA_POREZA', label: 'Utaja poreza' },
]

export const KIND_LABEL: Record<string, string> = {
  VIOLATION: 'Prekršaj',
  CRIME: 'Krivično delo',
}

export const typesForKind = (kind: string) => (kind === 'CRIME' ? CRIME_TYPES : VIOLATION_TYPES)

export const labelForOffenseType = (type?: string) => {
  if (!type) return '-'
  return [...VIOLATION_TYPES, ...CRIME_TYPES].find((t) => t.value === type)?.label ?? type
}
