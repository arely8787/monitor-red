<template>
  <!--
    El marco (barra lateral, barra superior) ahora vive una sola vez en
    AppShell.vue para que no se vuelva a montar en cada navegación y el
    indicador activo pueda deslizarse. Las páginas siguen usando <AppFrame>
    como contenedor de su contenido.
  -->
  <div class="page">
    <slot />
  </div>
</template>
