package service

import (
	"messaging-app/services/shared/dto"
	"messaging-app/services/shared/proto"

	"github.com/gin-gonic/gin"
)

func GetConversations(
	ctx *gin.Context,
	messagingClient proto.MessagingServiceClient,
	authClient proto.AuthServiceClient, userId string,
) ([]dto.ConversationInfoDTO, error) {
	resp, err := messagingClient.GetUserConversations(ctx.Request.Context(), &proto.GetUserConversationsRequest{
		UserId: userId,
	})
	if err != nil {
		return nil, err
	}

	// Step 1: Prepare DTOs in correct order
	conversations := make([]dto.ConversationInfoDTO, 0, len(resp.Conversations))
	contactIds := make([]string, 0)
	contactIdByConvoId := make(map[string]string)

	for _, convo := range resp.Conversations {

		if convo.IsGroup {
			// group chat — name already known
			conversations = append(conversations, dto.ConversationInfoDTO{
				Name:           convo.Name,
				ConversationId: convo.Id,
				HasNewMessages: convo.HasUnreadMessages,
				IsGroup:        true,
			})
			continue
		}

		// private 1:1 chat — determine the *other* user's ID
		var otherUserId string
		if convo.ParticipantUserIds[0] != userId {
			otherUserId = convo.ParticipantUserIds[0]
		} else {
			otherUserId = convo.ParticipantUserIds[1]
		}

		// store contact to resolve username later
		contactIds = append(contactIds, otherUserId)
		contactIdByConvoId[convo.Id] = otherUserId

		// placeholder — we’ll fill Name later
		conversations = append(conversations, dto.ConversationInfoDTO{
			Name:           "", // will fill later
			ConversationId: convo.Id,
			HasNewMessages: convo.HasUnreadMessages,
			ParticipantId:  otherUserId,
			IsGroup:        false,
		})
	}

	// Step 2: Fetch usernames for private chat participants
	userNamesResp, err := authClient.GetUsernames(ctx.Request.Context(), &proto.GetUsernameRequest{
		UserIds: contactIds,
	})
	if err != nil {
		return nil, err
	}

	// Step 3: Build a quick lookup map for userId → username
	usernameById := make(map[string]string)
	for _, u := range userNamesResp.GetUsernamesAndIds() {
		usernameById[u.UserId] = u.Username
	}

	// Step 4: Fill missing names in place, preserving order
	for i, convo := range conversations {
		if convo.Name == "" { // only 1:1 chats had empty name
			if contactId, ok := contactIdByConvoId[convo.ConversationId]; ok {
				if username, ok := usernameById[contactId]; ok {
					conversations[i].Name = username
				} else {
					conversations[i].Name = "Unknown"
				}
			}
		}
	}
	return conversations, nil
}
