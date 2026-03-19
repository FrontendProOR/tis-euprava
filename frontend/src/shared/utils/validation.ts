// Validation utilities for citizen profile and forms

export interface ValidationError {
  [key: string]: string
}

export const validateJMBG = (jmbg: string): string => {
  if (!jmbg || !jmbg.trim()) return 'JMBG je obavezan'
  if (!/^\d{13}$/.test(jmbg)) return 'JMBG mora imati tačno 13 cifara'
  return ''
}

export const validatePhoneNumber = (phone: string): string => {
  if (!phone || !phone.trim()) return 'Telefonski broj je obavezan'
  // Serbian phone formats: +381..., 06..., or 0381...
  const phoneRegex = /^(\+381|0)[0-9\s\-()]{8,}$/
  if (!phoneRegex.test(phone.replace(/\s/g, ''))) {
    return 'Unesite validan telefonski broj (npr. +381 60 123 4567 ili 060 123 4567)'
  }
  return ''
}

export const validateDateOfBirth = (date: string): string => {
  if (!date || !date.trim()) return 'Datum rodjenja je obavezan'
  const birthDate = new Date(date)
  const today = new Date()
  const age = today.getFullYear() - birthDate.getFullYear()
  if (age < 18) return 'Korisnik mora biti punoletan'
  if (age > 120) return 'Unesite validan datum rodjenja'
  return ''
}

export const validatePostalCode = (code: string): string => {
  if (!code || !code.trim()) return 'Poštanski broj je obavezan'
  // Serbian postal codes are 5-6 digits (e.g., 11000, 24420)
  if (!/^\d{5,6}$/.test(code.replace(/\s/g, ''))) {
    return 'Poštanski broj mora sadržati 5-6 cifara'
  }
  return ''
}

export const validateCity = (city: string): string => {
  if (!city || !city.trim()) return 'Grad je obavezan'
  if (city.trim().length < 2) return 'Grad mora imati najmanje 2 karaktera'
  return ''
}

export const validateStreet = (street: string): string => {
  if (!street || !street.trim()) return 'Ulica je obavezna'
  if (street.trim().length < 2) return 'Ulica mora imati najmanje 2 karaktera'
  return ''
}

export const validateStreetNumber = (number: string): string => {
  if (!number || !number.trim()) return 'Broj je obavezan'
  return ''
}

export const validateMunicipality = (municipality: string): string => {
  if (!municipality || !municipality.trim()) return 'Opština je obavezna'
  return ''
}

export const validateEmail = (email: string): string => {
  if (!email || !email.trim()) return 'Email je obavezan'
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  if (!emailRegex.test(email)) return 'Unesite validan email'
  return ''
}

export const validateFirstName = (name: string): string => {
  if (!name || !name.trim()) return 'Ime je obavezno'
  if (name.trim().length < 2) return 'Ime mora imati najmanje 2 karaktera'
  return ''
}

export const validateLastName = (name: string): string => {
  if (!name || !name.trim()) return 'Prezime je obavezno'
  if (name.trim().length < 2) return 'Prezime mora imati najmanje 2 karaktera'
  return ''
}

export const validateGenericField = (value: string, fieldName: string): string => {
  if (!value || !value.trim()) return `${fieldName} je obavezan`
  return ''
}

// Validate entire profile
export interface ProfileData {
  firstName: string
  lastName: string
  email: string
  jmbg: string
  dateOfBirth: string
  phoneNumber: string
  street: string
  number: string
  city: string
  postalCode: string
  municipality: string
}

export const validateProfile = (profile: ProfileData): ValidationError => {
  const errors: ValidationError = {}

  const firstNameErr = validateFirstName(profile.firstName)
  if (firstNameErr) errors.firstName = firstNameErr

  const lastNameErr = validateLastName(profile.lastName)
  if (lastNameErr) errors.lastName = lastNameErr

  const emailErr = validateEmail(profile.email)
  if (emailErr) errors.email = emailErr

  const jmbgErr = validateJMBG(profile.jmbg)
  if (jmbgErr) errors.jmbg = jmbgErr

  const phoneErr = validatePhoneNumber(profile.phoneNumber)
  if (phoneErr) errors.phoneNumber = phoneErr

  const dobErr = validateDateOfBirth(profile.dateOfBirth)
  if (dobErr) errors.dateOfBirth = dobErr

  const streetErr = validateStreet(profile.street)
  if (streetErr) errors.street = streetErr

  const streetNumErr = validateStreetNumber(profile.number)
  if (streetNumErr) errors.number = streetNumErr

  const cityErr = validateCity(profile.city)
  if (cityErr) errors.city = cityErr

  const postalErr = validatePostalCode(profile.postalCode)
  if (postalErr) errors.postalCode = postalErr

  const municipalityErr = validateMunicipality(profile.municipality)
  if (municipalityErr) errors.municipality = municipalityErr

  return errors
}

export const hasValidationErrors = (errors: ValidationError): boolean => {
  return Object.values(errors).some(err => err !== '')
}

export const getFirstValidationError = (errors: ValidationError): string => {
  return Object.values(errors).find(err => err !== '') || ''
}
