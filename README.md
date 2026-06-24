# Diseño y Desarrollo de una API REST con Go y Gin

La empresa necesita una API REST para gestionar los registros de clientes. La API debe permitir la creación, lectura, actualización y eliminación de registros. Los clientes tienen atributos como nombre, correo electrónico y fecha de nacimiento. La API debe manejar correctamente los errores y proporcionar respuestas adecuadas. Los registros deben ser persistentes y la API debe ser idempotente en las operaciones de creación y actualización.

## Informacion General

| Campo | Valor |
|-------|-------|
| **Tema** | Go Gin API |
| **Nivel** | junior-l1 |
| **Tipo** | practical |
| **Tiempo estimado** | 8 horas |

## Fases del Reto

### Fase 0: Configuración del Proyecto

**Objetivo:** Obtener el proyecto base funcional enviando el Código Base a un asistente de IA, que lo analizará, corregirá errores y generará un ZIP listo para usar.

**Tiempo estimado:** 15-30 minutos

**Instrucciones:**

- Asegúrate de tener instalado para ejecutar el proyecto: Go 1.21+, VS Code o GoLand.
- Copia todo el contenido del campo **Código Base** de este reto — incluyendo el texto de instrucciones que aparece al inicio.
- Abre un asistente de IA (Claude en claude.ai, ChatGPT o Gemini — se recomienda Claude), pega el contenido copiado en el chat y envíalo.
- El asistente analizará los archivos, corregirá errores y generará un archivo ZIP descargable. Descárgalo y extráelo en la carpeta donde quieras trabajar.
- Ejecuta `go build ./...`. Si no hay errores, estás listo.

**Entregable:** El proyecto compila/arranca sin errores.

<details>
<summary>Pistas de conocimiento</summary>

- Copia el Código Base completo incluyendo el texto de instrucciones al inicio — esas instrucciones le indican al asistente exactamente qué hacer con los archivos.
- Si el asistente no genera el ZIP automáticamente al terminar el análisis, escríbele: "genera el ZIP ahora".
- Si el proyecto tiene errores al arrancar, comparte el mensaje de error con el mismo asistente para que lo corrija.

</details>

### Fase 1: Definición del Modelo de Datos

**Objetivo:** Definir el modelo de datos para los registros de clientes.

**Tiempo estimado:** 2 horas

**Instrucciones:**

- Identificar los atributos necesarios para un registro de cliente.
- Definir las restricciones y validaciones para cada atributo.
- Establecer las relaciones entre los registros si fueran necesarias.

**Entregable:** Modelo de datos para los registros de clientes.

<details>
<summary>Pistas de conocimiento</summary>

- Considera los tipos de datos apropiados para cada atributo.
- Piensa en las validaciones necesarias para garantizar la integridad de los datos.

</details>

### Fase 2: Implementación de la API REST

**Objetivo:** Implementar la API REST para gestionar los registros de clientes.

**Tiempo estimado:** 4 horas

**Instrucciones:**

- Crear las rutas necesarias para las operaciones CRUD.
- Implementar la lógica de negocio para cada ruta.
- Manejar los errores y proporcionar respuestas adecuadas.

**Entregable:** API REST funcional para gestionar los registros de clientes.

<details>
<summary>Pistas de conocimiento</summary>

- Utiliza Gin para crear las rutas y manejar las solicitudes.
- Implementa la lógica de negocio en cada ruta para crear, leer, actualizar y eliminar registros.

</details>

### Fase 3: Persistencia de los Registros

**Objetivo:** Hacer que los registros de clientes sean persistentes.

**Tiempo estimado:** 2 horas

**Instrucciones:**

- Configurar la conexión a la base de datos.
- Implementar la persistencia de los registros en la base de datos.
- Garantizar la idempotencia en las operaciones de creación y actualización.

**Entregable:** API REST con persistencia de los registros de clientes.

<details>
<summary>Pistas de conocimiento</summary>

- Utiliza GORM para interactuar con la base de datos.
- Implementa la lógica necesaria para garantizar la idempotencia en las operaciones de creación y actualización.

</details>

## Dimensiones Evaluadas

- **queEs**: ¿Qué es un modelo de datos y por qué es importante en una API REST?
- **paraQueSirve**: ¿Para qué sirve cada ruta de la API REST y cómo se relacionan con las operaciones CRUD?
- **comoSeUsa**: ¿Cómo se utiliza Gin para crear rutas y manejar solicitudes en una API REST?
- **erroresComunes**: ¿Cuáles son los errores comunes que pueden ocurrir al implementar una API REST y cómo se manejan?

## Criterios de Evaluacion

- Definición correcta del modelo de datos para los registros de clientes.
- Implementación funcional de la API REST con las rutas necesarias para las operaciones CRUD.
- Manejo correcto de errores y respuestas adecuadas en la API REST.
- Persistencia correcta de los registros de clientes en la base de datos.
- Garantía de idempotencia en las operaciones de creación y actualización.

---

*Reto generado automaticamente por Challenge Generator - Pragma*
