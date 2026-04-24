import React from 'react'
import type { ServiceInfo } from '../types'

interface Theme {
  name: string
  bg: string
  card: string
  header: string
  text: string
  accent: string
  border: string
  hover: string
}

interface ServiceSelectorProps {
  services: ServiceInfo[]
  selectedService: string
  onServiceChange: (serviceId: string) => void
  theme?: Theme
}

const ServiceSelector: React.FC<ServiceSelectorProps> = ({
  services,
  selectedService,
  onServiceChange,
  theme,
}) => {
  const t = theme || {
    bg: 'bg-gray-50',
    card: 'bg-white',
    header: 'bg-gray-100',
    text: 'text-gray-800',
    accent: 'bg-blue-600',
    border: 'border-gray-200',
    hover: 'hover:bg-gray-100',
  }

  return (
    <div className={`${t.card} rounded-lg shadow p-4 mb-4 ${t.border} border`}>
      <h2 className={`text-lg font-medium ${t.text} mb-3`}>服务类型</h2>
      <div className="flex flex-wrap gap-2">
        {services.map((service) => (
          <button
            key={service.id}
            className={`px-3 py-2 rounded-md text-sm font-medium transition-colors ${
              selectedService === service.id
                ? `${t.accent} text-white`
                : `${t.header} ${t.text} ${t.hover}`
            }`}
            onClick={() => onServiceChange(service.id)}
          >
            {service.name}
          </button>
        ))}
      </div>
    </div>
  )
}

export default ServiceSelector
