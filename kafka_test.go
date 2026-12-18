package openmock

import (
	"testing"

	"github.com/Shopify/sarama"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaramaConfigs(t *testing.T) {
	t.Run("sets protocol version and custom client ID", func(t *testing.T) {
		om := &OpenMock{KafkaClientID: "escreen-mockr"}

		consumerCfg, _ := om.saramaConsumerConfig()
		require.NoError(t, consumerCfg.Validate())
		assert.Equal(t, sarama.V2_1_0_0, consumerCfg.Version)
		assert.Equal(t, "escreen-mockr", consumerCfg.ClientID)

		producerCfg, _ := om.saramaProducerConfig()
		require.NoError(t, producerCfg.Validate())
		assert.Equal(t, sarama.V2_1_0_0, producerCfg.Version)
		assert.Equal(t, "escreen-mockr", producerCfg.ClientID)
	})

	t.Run("keeps default client ID when KafkaClientID is empty", func(t *testing.T) {
		om := &OpenMock{}

		consumerCfg, _ := om.saramaConsumerConfig()
		require.NoError(t, consumerCfg.Validate())
		assert.Equal(t, sarama.V2_1_0_0, consumerCfg.Version)
		assert.Equal(t, "sarama", consumerCfg.ClientID)

		producerCfg, _ := om.saramaProducerConfig()
		require.NoError(t, producerCfg.Validate())
		assert.Equal(t, sarama.V2_1_0_0, producerCfg.Version)
		assert.Equal(t, "sarama", producerCfg.ClientID)
	})
}
