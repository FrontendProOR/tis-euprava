// Appointment scheduling utilities

const WORKING_START_HOUR = 8 // 08:00
const WORKING_END_HOUR = 18   // 18:00
const SLOT_DURATION_MINUTES = 30

/**
 * Generate available appointment slots for a date
 * Working hours: 8:00 - 18:00
 * Slot duration: 30 minutes
 */
export const generateTimeSlots = (date: Date): Date[] => {
  const slots: Date[] = []
  const currentDate = new Date()
  const slotDate = new Date(date)
  
  // Don't generate slots for past dates
  if (slotDate.toDateString() === currentDate.toDateString()) {
    // For today, start from next hour on the hour
    const nextHour = currentDate.getHours() + 1
    slotDate.setHours(nextHour, 0, 0, 0)
  } else if (slotDate < currentDate) {
    return [] // Can't schedule in the past
  } else {
    // For future dates, start from 8:00 AM
    slotDate.setHours(WORKING_START_HOUR, 0, 0, 0)
  }

  // Generate slots for working hours
  for (let hour = slotDate.getHours(); hour < WORKING_END_HOUR; hour++) {
    for (let minute = 0; minute < 60; minute += SLOT_DURATION_MINUTES) {
      const slotTime = new Date(slotDate)
      slotTime.setHours(hour, minute, 0, 0)
      
      // Only add if within working hours
      if (slotTime.getHours() >= WORKING_START_HOUR && slotTime.getHours() < WORKING_END_HOUR) {
        slots.push(slotTime)
      }
    }
  }

  return slots
}

/**
 * Filter out booked slots from available slots
 */
export const getAvailableSlots = (
  date: Date,
  bookedAppointments: any[]
): Date[] => {
  const allSlots = generateTimeSlots(date)
  const bookedTimes = new Set<string>()

  bookedAppointments.forEach(apt => {
    if (apt?.status === 'CANCELLED') return
    const rawDateTime = apt?.dateTime ?? apt?.date_time
    if (!rawDateTime) return
    const aptDate = new Date(rawDateTime)
    if (Number.isNaN(aptDate.getTime())) return
    if (aptDate.toDateString() === date.toDateString()) {
      const key = `${aptDate.getHours()}:${String(aptDate.getMinutes()).padStart(2, '0')}`
      bookedTimes.add(key)
    }
  })

  return allSlots.filter(slot => {
    const key = `${slot.getHours()}:${String(slot.getMinutes()).padStart(2, '0')}`
    return !bookedTimes.has(key)
  })
}

/**
 * Format time slot for display
 */
export const formatTimeSlot = (date: Date): string => {
  const hours = String(date.getHours()).padStart(2, '0')
  const minutes = String(date.getMinutes()).padStart(2, '0')
  return `${hours}:${minutes}`
}

/**
 * Get next 14 days available for appointments
 */
export const getNextAvailableDates = (): Date[] => {
  const dates: Date[] = []
  const current = new Date()
  
  for (let i = 1; i <= 14; i++) {
    const date = new Date(current)
    date.setDate(current.getDate() + i)
    date.setHours(0, 0, 0, 0)
    dates.push(date)
  }
  
  return dates
}

export const formatDateInputValue = (date: Date): string => {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

/**
 * Format date for display
 */
export const formatDateForDisplay = (date: Date): string => {
  const days = ['Nedelja', 'Ponedeljak', 'Utorak', 'Sreda', 'Četvrtak', 'Petak', 'Subota']
  const months = ['Jan', 'Feb', 'Mar', 'Apr', 'Maj', 'Jun', 'Jul', 'Avg', 'Sep', 'Okt', 'Nov', 'Dec']
  
  const dayName = days[date.getDay()]
  const day = date.getDate()
  const month = months[date.getMonth()]
  
  return `${dayName}, ${day}. ${month}`
}

/**
 * Format complete appointment datetime for display
 */
export const formatApointmentDateTime = (date: Date): string => {
  return `${formatDateForDisplay(date)} u ${formatTimeSlot(date)}`
}
