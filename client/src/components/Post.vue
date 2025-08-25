<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import { createPopper, type Instance } from "@popperjs/core";
import threeDots from "../assets/threeDots.png";

const { editMode = true, text } = defineProps<{
  lastName: string;
  firstName: string;
  username: string;
  avatarLink: string;
  date: string; // TODO change type to date
  text: string;
  contextMenu?: {
    label: string;
    onClick?: (event: Event) => void;
  }[];
  editMode?: boolean;
}>();

const emit = defineEmits<{
  (e: "edited", text: string): void;
}>();

const currentText = ref(text);

function onEditEnd() {
  emit("edited", currentText.value);
}

const isMenuOpen = ref(false);

const menuRef = ref(null as any);
const threeDotsRef = ref<HTMLImageElement>(null!);
const popperInstance = ref<Instance>(null!);

onMounted(() => {
  if (!popperInstance.value) {
    console.log(threeDotsRef.value);
    console.log(menuRef.value);
    popperInstance.value = createPopper(threeDotsRef.value, menuRef.value, {
      placement: "left-end",
    });
  }
});

function toggleMenu() {
  if (!isMenuOpen.value) {
    setTimeout(() => {
      document.addEventListener(
        "click",
        () => {
          console.log("here");
          isMenuOpen.value = false;
        },
        { once: true },
      );
    }, 0);
  }

  isMenuOpen.value = !isMenuOpen.value;
  popperInstance.value.update();
}

onUnmounted(() => {
  popperInstance.value?.destroy();
});
</script>

<template>
  <div class="post">
    <img :src="avatarLink" alt="avatar" class="avatar" />
    <div class="post-text">
      <p class="header">
        <span class="name">{{ lastName }} {{ firstName }}</span> {{ username }} • {{ date }}
      </p>
      <p v-if="!editMode" class="main-text">{{ text }}</p>
      <div v-else class="edit-block">
        <textarea v-model="currentText" autofocus></textarea>
        <button @click="onEditEnd">Сохранить</button>
      </div>
    </div>
    <img :src="threeDots" alt="more" class="three-dots" ref="threeDotsRef" @click="toggleMenu()" />
    <div class="menu" v-show="isMenuOpen" ref="menuRef" v-if="contextMenu">
      <ul>
        <li v-for="item of contextMenu" @click.prevent="item.onClick">{{ item.label }}</li>
      </ul>
    </div>
  </div>
</template>

<style scoped lang="less">
.post {
  display: flex;
  flex-direction: row;
  justify-content: flex-start;
  align-items: flex-start;
  position: relative;
  .avatar {
    height: 75px;
    width: 75px;
    border: 0.5px solid #000000;
    border-radius: 50%;
  }

  .post-text {
    margin-top: 15px;
    margin-left: 15px;

    .header {
      font-weight: 200;
      font-size: 17px;
      color: #848484;
      .name {
        font-weight: 400;
        font-size: 22px;
        color: #000000;
      }
    }

    .main-text,
    .edit-block {
      margin-top: 12px;
      font-weight: 200;
      font-size: 20px;
    }

    .edit-block {
      textarea {
        width: 100%;
        border: 2px solid #ccc;
        border-radius: 4px;
        background-color: #f8f8f8;
        font-size: 16px;
        resize: none;
        outline: none;
      }

      button {
        cursor: pointer;
        position: absolute;
        right: 0px;
        bottom: 0px;
        background: #ffc700;
        border: none;
        border-radius: 1em;
        font-size: 18px;
        padding: 0.5em 0.8em;
        color: #ffffff;

        &:hover {
          background: darken(#ffc700, 4%);
        }
      }
    }
  }

  .three-dots {
    cursor: pointer;
    width: 40px;
    height: 20px;
    position: absolute;
    right: 0px;
    top: 0px;
  }

  .menu {
    position: absolute;
    // position: fixed;
    // bottom: 50px;
    // right: 50px;

    border: 0.2px solid #000000;
    box-shadow: 3px 3px 3px 3px rgba(0, 0, 0, 0.05);
    border-radius: 10px;
    background-color: #fff;

    ul {
      padding: 25px 32px;
      list-style: none;
      font-weight: 200;
      font-size: 22px;

      li {
        user-select: none;
        cursor: pointer;
        display: block;
        text-align: center;

        &:hover {
          color: #a3a3a3;
        }
        &:not(:first-child) {
          margin-top: 16px;
        }
      }
    }
  }
}
</style>
