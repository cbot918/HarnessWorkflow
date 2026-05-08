<script setup>
</script>

<template>
  <section class="profile-page">
    <div class="profile-header">
      <div class="profile-avatar">
        <span class="profile-avatar__initials">JD</span>
      </div>
      <div class="profile-info">
        <h1 class="profile-info__name">Jane Doe</h1>
        <p class="profile-info__bio">Bio placeholder text — tell the world a little about yourself.</p>
        <a class="profile-info__link" href="#">Visit website</a>
      </div>
    </div>

    <div class="profile-actions">
      <button class="profile-actions__edit" type="button">Edit</button>
    </div>
  </section>
</template>

<style scoped>
.profile-page {
  background: #fff;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  padding: 1.5rem;
  margin-top: 1rem;
}

.profile-header {
  display: flex;
  align-items: flex-start;
  gap: 1.25rem;
}

.profile-avatar {
  width: 64px;
  height: 64px;
  border-radius: 50%;
  background: #222;
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.profile-avatar__initials {
  color: #fff;
  font-size: 1.25rem;
  font-weight: 600;
}

.profile-info {
  display: flex;
  flex-direction: column;
  gap: 0.4rem;
}

.profile-info__name {
  font-size: 1.25rem;
  font-weight: 700;
  margin: 0;
  color: #111;
}

.profile-info__bio {
  font-size: 0.9rem;
  color: #555;
  margin: 0;
}

.profile-info__link {
  font-size: 0.875rem;
  color: #0070f3;
  text-decoration: none;
}

.profile-info__link:hover {
  text-decoration: underline;
}

.profile-actions {
  margin-top: 1.25rem;
  display: flex;
  justify-content: flex-end;
}

.profile-actions__edit {
  background: #222;
  color: #fff;
  border: none;
  border-radius: 6px;
  padding: 0.5rem 1.25rem;
  font-size: 0.9rem;
  cursor: pointer;
}

.profile-actions__edit:hover {
  background: #444;
}
</style>
