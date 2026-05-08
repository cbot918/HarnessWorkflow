<script setup>
</script>

<template>
  <section class="comment-section">
    <h2 class="comment-section__title">Comments</h2>

    <ul class="comment-list">
      <li class="comment">
        <span class="comment__author">Alice</span>
        <p class="comment__text">Great post! Really enjoyed reading this.</p>
      </li>
      <li class="comment">
        <span class="comment__author">Bob</span>
        <p class="comment__text">Thanks for sharing — very informative!</p>
      </li>
    </ul>

    <div class="comment-form">
      <label class="comment-form__label" for="new-comment">Add a comment</label>
      <textarea
        id="new-comment"
        class="comment-form__input"
        placeholder="Write your comment here…"
        rows="3"
      ></textarea>
      <button class="comment-form__submit" type="button">Post</button>
    </div>
  </section>
</template>

<style scoped>
.comment-section {
  background: #fff;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  padding: 1.5rem;
  margin-top: 1rem;
}

.comment-section__title {
  font-size: 1.1rem;
  font-weight: 600;
  margin-bottom: 1rem;
}

.comment-list {
  list-style: none;
  padding: 0;
  margin: 0 0 1.25rem;
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.comment {
  background: #f9f9f9;
  border-radius: 6px;
  padding: 0.75rem 1rem;
}

.comment__author {
  display: block;
  font-weight: 600;
  font-size: 0.875rem;
  margin-bottom: 0.25rem;
  color: #333;
}

.comment__text {
  font-size: 0.9rem;
  color: #555;
  margin: 0;
}

.comment-form {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}

.comment-form__label {
  font-size: 0.875rem;
  font-weight: 600;
  color: #333;
}

.comment-form__input {
  width: 100%;
  border: 1px solid #ccc;
  border-radius: 6px;
  padding: 0.6rem 0.75rem;
  font-family: inherit;
  font-size: 0.9rem;
  resize: vertical;
}

.comment-form__input:focus {
  outline: none;
  border-color: #555;
}

.comment-form__submit {
  align-self: flex-end;
  background: #222;
  color: #fff;
  border: none;
  border-radius: 6px;
  padding: 0.5rem 1.25rem;
  font-size: 0.9rem;
  cursor: pointer;
}

.comment-form__submit:hover {
  background: #444;
}
</style>
