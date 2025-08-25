<script setup lang="ts">
const {
  avatarLink,
  firstName,
  lastName,
  isAlreadySubscribed = false,
} = defineProps<{
  avatarLink: string;
  firstName: string;
  lastName: string;
  username: string;
  isAlreadySubscribed?: boolean;
}>();
</script>

<template>
  <div class="profile">
    <div class="left-block">
      <img :src="avatarLink" :alt="lastName + ' ' + lastName" />
      <div class="description">
        <span class="name">{{ lastName }} {{ firstName }}</span> <br />
        <span class="username">{{ username }}</span>
      </div>
    </div>
    <button :class="!isAlreadySubscribed ? 'active' : 'passive'">{{ !isAlreadySubscribed ? "Читать" : "Отписаться" }}</button>
  </div>
</template>

<style scoped lang="less">
.profile {
  display: flex;
  flex-direction: row;
  justify-content: space-between;
  align-items: center;

  .left-block {
    display: flex;
    flex-direction: row;
    justify-content: start;
    align-items: center;

    img {
      margin-right: 20px;
      width: 75px;
      height: 75px;
      object-fit: cover;
      border-radius: 50%;
    }

    .name {
      font-size: 22px;
    }

    .username {
      color: #848484;
      font-size: 16px;
    }
  }

  button {
    border: none;
    padding: 13px 20px;
    border-radius: 33.5px;
    // font-weight: 700;
    font-size: 22px;
    /* identical to box height */

    &.active {
      color: #ffffff;
      background: #ffc700;
    }

    &.passive {
      color: #565656;
      background: #e5e5e5;
    }
  }
}
</style>
