<script setup lang="ts">
import { onMounted, onUnmounted, ref } from "vue";
import MdCloseIcon from "vue-ionicons/dist/md-close.vue";
import addIcon from "../assets/icons/add.png";
import removeIcon from "../assets/icons/remove.png";

const emit = defineEmits<{
  (e: "close"): void;
}>();

const overlayRef = ref<HTMLDivElement>(null!);

function onClick(event: MouseEvent) {
  if (event.target == overlayRef.value) {
    ready.value = false;
    setTimeout(() => {
      emit("close");
    }, 500);
  }
}

const ready = ref(false);

onMounted(() => {
  document.body.style.overflow = "hidden";
  setTimeout(() => {
    ready.value = true;
  }, 0);
});

onUnmounted(() => {
  document.body.style.overflow = "inherit";
});
</script>

<template>
  <div class="overlay" :class="{ ready: ready }" @click="onClick" ref="overlayRef" id="overlay">
    <div class="main-content">
      <div class="header">
        <p>Изменить профиль</p>
        <MdCloseIcon class="icon" />
      </div>
      <div class="change-image-block">
        <div class="inner-container">
          <div class="buttons">
            <div class="collumn">
              <img :src="addIcon" alt="add icon" />
              <p>Добавить</p>
            </div>
            <div class="collumn">
              <img :src="removeIcon" alt="remove icon" />
              <p>Удалить</p>
            </div>
          </div>
        </div>
      </div>
      <div class="name">
        <label for="name">Имя</label>
        <input type="text" id="name" name="name" value="Владимир Ярцев" />
      </div>
      <div class="description">
        <label for="description">О себе</label>
        <textarea rows="3" id="description"></textarea>
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.overlay {
  position: fixed;
  width: 100vw;
  height: 100vh;
  left: 0;
  top: 0;
  background-color: rgba(#000, 0.25);

  display: flex;
  justify-content: flex-start;
  flex-direction: column;
  align-items: center;
  z-index: 100;

  @margin: 19px;

  opacity: 0;
  transition: opacity 0.5s ease-out;
  &.ready {
    opacity: 1;
  }

  .main-content {
    background: #ffffff;
    border-radius: 23px;
    margin-top: 120px;
    width: 650px;
    height: 600px;

    display: flex;
    flex-direction: column;
    justify-content: flex-start;
    align-items: stretch;

    .header {
      display: flex;
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
      margin: @margin;

      .icon {
        cursor: pointer;
        height: 1em;
        width: 1em;
      }
    }

    .change-image-block {
      height: 200px;
      background: url(../assets/wallpaperMock.png);
      background-attachment: cover;
      background-position: center;
      background-size: cover;
      position: relative;

      .inner-container {
        width: 100%;
        height: 100%;
        background-color: #fff6;
        display: flex;
        flex-direction: column;
        justify-content: center;
        align-items: center;

        .buttons {
          font-size: 18px;
          line-height: 21px;

          color: #000000;

          display: flex;
          flex-direction: row;
          justify-content: space-between;
          align-items: center;

          .collumn {
            display: flex;
            flex-direction: column;
            justify-content: flex-start;
            align-items: center;
            padding: 0 7px;
            cursor: pointer;

            img {
              height: 2.5em;
              width: 2.5em;
              margin-bottom: 0.3em;
            }
          }
        }
      }
    }

    .name,
    .description {
      margin: @margin;
      border: 1px solid #ffc700;
      border-radius: 9px;
      padding: 8px 14px;

      font-weight: 200;
      font-size: 18px;
      line-height: 22px;

      label {
        font-size: 0.8em;
        color: #848484;
      }

      input,
      textarea {
        display: block;
        width: 100%;
        margin-top: 7px;
        outline: 0;
        border: none;

        font-weight: 200;
        font-size: 18px;
        line-height: 22px;
      }
    }
  }
}
</style>
