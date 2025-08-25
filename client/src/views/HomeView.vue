<script setup lang="ts">
import MainLayout from "@/layouts/MainLayout.vue";
import Post from "@/components/Post.vue";
import avatarMock from "../assets/avatarMock.png";
import homePostAvatarMock from "../assets/homePostAvatarMock.png";
import { ref } from "vue";

const text = ref(
  "Появился, значит, в Зоне Чёрный сталкер. К лагерю ночью повадился ходить и там сует руку в палатку и говорит: «Водички попить!» А если не дашь хлебнуть из фляжки или наружу полезешь — пришибет! А раз мужик один решил пошутить: вылез тихо из палатки, надел кожаную перчатку и полез к соседям в палатку. Полез, значит, и попрошайничает жалостно: «Водички, водички попить…» А тут из палатки навстречу высовывается рука и за горло его — цап! И сиплый голосок отзывается тихонько: «А тебе моя водичка зачем нужна?!»",
);
</script>

<template>
  <MainLayout>
    <div class="home-container">
      <div class="header-text">
        <h2>
          <p>Главная</p>
          <div class="line"></div>
        </h2>
      </div>

      <div class="text-input">
        <img :src="avatarMock" alt="avatar" />
        <input type="text" placeholder="Что у вас здесь происходит?" />
      </div>

      <div class="posts">
        <Post
          :avatar-link="homePostAvatarMock"
          :text="text"
          first-name="Сергей"
          last-name="Дмитриенко"
          username="@dmitryserg"
          date="30.05.2022 г."
        />
      </div>
    </div>
  </MainLayout>
</template>

<style scoped lang="less">
.home-container {
  margin: 0 20px;

  .header-text {
    display: flex;
    flex-direction: column;
    justify-content: start;
    align-items: center;
    h2 {
      display: inline-flex;
      flex-direction: column;
      justify-content: flex-start;
      align-items: center;
      font-weight: 300;
      font-size: 28px;
      line-height: 1em;

      .line {
        margin-top: 3px;
        height: 6px;
        width: 110%;
        background: #ffc700;
        border-radius: 65px;
      }
    }
  }

  .text-input {
    margin-top: 24px;
    width: 100%;
    border: none;
    padding: 20px;
    border-bottom: 0.2px solid #000;

    display: flex;
    justify-content: flex-start;
    align-items: center;

    img {
      width: 80px;
      height: 80px;
      border: 0.5px solid #000000;
      border-radius: 50%;
    }

    input {
      margin-left: 15px;
      border: none;
      font-size: 26px;
      line-height: 31px;
      width: 80%;
      outline: none;

      &:placeholder-shown {
        color: #848484;
        font-weight: 300;
      }
    }
  }

  .posts {
    margin-top: 60px;
  }
}
</style>
